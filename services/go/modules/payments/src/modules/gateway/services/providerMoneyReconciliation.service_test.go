package services

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	moneytesting "nantty/modules/ledger/src/databases/moneyTesting"
	"nantty/modules/ledger/src/loaders"
	"nantty/modules/payments/src/configs"
	"nantty/modules/payments/src/container"
	"nantty/modules/payments/src/generated/ent"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/migrations"
)

func TestStaleReconciliationDoesNotOverwriteAuthoritativeSuccess(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	db := moneytesting.OpenTestDatabaseOrSkip(t)
	schema := moneytesting.CreateFreshSchemaWithMigrations(t, db, "payments", migrations.Files)
	settings := configs.PaymentsSettings{}
	settings.Money.DatabaseSchema = schema
	resources := loaders.MoneyModuleResources{Database: db, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	c, err := container.NewPaymentsContainer(resources, settings, container.Overrides{
		Providers: map[string]interfaces.PaymentProvider{"bachs": nil}, StoreVerifiers: map[string]interfaces.StoreReceiptVerifier{},
	})
	if err != nil {
		t.Fatal(err)
	}
	gateway := &PaymentGateway{Container: c}
	intent := interfaces.ProviderMoneyLeg{
		OperationType: "payout", OperationReference: "race-reconciliation-1", Provider: "bachs", Leg: "collect",
		IdempotencyKey: "race-reconciliation-1:collect", SourceRef: "acct_source", DestinationRef: "platform",
		AmountMinor: 100, Currency: "NGN",
	}
	old := time.Now().UTC().Add(-25 * time.Hour)
	leg, err := c.Client(db).ProviderMoneyLeg.Create().
		SetOperationType(intent.OperationType).SetOperationReference(intent.OperationReference).SetProvider(intent.Provider).
		SetLeg(intent.Leg).SetIdempotencyKey(intent.IdempotencyKey).SetSourceRef(intent.SourceRef).
		SetDestinationRef(intent.DestinationRef).SetAmountMinor(intent.AmountMinor).SetFeeMinor(0).SetCurrency(intent.Currency).
		SetCreatedAt(old).SetSubmittedAt(old).SetStatus(providermoneyleg.StatusPending).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	reached, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	client := c.Client(db)
	client.ProviderMoneyLeg.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, mutation ent.Mutation) (ent.Value, error) {
			if mutation.Op() == ent.OpUpdate {
				close(reached)
				select {
				case <-resume:
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			return next.Mutate(ctx, mutation)
		})
	})
	go func() {
		defer close(done)
		gateway.requireStaleMoneyLegReconciliationWithClient(ctx, client, intent.OperationType, intent.OperationReference)
	}()
	select {
	case <-reached:
	case <-ctx.Done():
		t.Fatal("stale update did not reach the barrier")
	}
	if err := (gatewayMoneyLegObserver{gateway: gateway}).AfterMoneyLeg(ctx, intent, "tr_paid", "paid", ""); err != nil {
		t.Fatal(err)
	}
	close(resume)
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("stale update did not finish")
	}
	got, err := c.Client(db).ProviderMoneyLeg.Get(ctx, leg.ID)
	if err != nil || got.Status != providermoneyleg.StatusSucceeded || got.ProviderID != "tr_paid" {
		t.Fatalf("authoritative success was overwritten: leg %+v, error %v", got, err)
	}
	if err := (gatewayMoneyLegObserver{gateway: gateway}).AfterMoneyLeg(ctx, intent, "tr_other", "paid", ""); err == nil {
		t.Fatal("conflicting provider ID must be rejected even for a terminal leg")
	}
}
