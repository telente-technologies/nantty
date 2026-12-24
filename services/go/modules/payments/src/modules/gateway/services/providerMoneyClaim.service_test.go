package services

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	moneytesting "nantty/modules/ledger/src/databases/moneyTesting"
	"nantty/modules/ledger/src/loaders"
	"nantty/modules/payments/src/configs"
	"nantty/modules/payments/src/container"
	"nantty/modules/payments/src/generated/ent/providermoneyleg"
	"nantty/modules/payments/src/interfaces"
	"nantty/modules/payments/src/migrations"
)

func TestMoneyLegClaimRecoveryAndSubmissionFencing(t *testing.T) {
	ctx := context.Background()
	db := moneytesting.OpenTestDatabaseOrSkip(t)
	schema := moneytesting.CreateFreshSchemaWithMigrations(t, db, "payments", migrations.Files)
	settings := configs.PaymentsSettings{}
	settings.Money.DatabaseSchema = schema
	now := time.Now().UTC()
	c, err := container.NewPaymentsContainer(loaders.MoneyModuleResources{Database: db, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}, settings, container.Overrides{
		Providers: map[string]interfaces.PaymentProvider{"bachs": nil}, StoreVerifiers: map[string]interfaces.StoreReceiptVerifier{},
	})
	if err != nil {
		t.Fatal(err)
	}
	c.Now = func() time.Time { return now }
	intent := interfaces.ProviderMoneyLeg{OperationType: "movement", OperationReference: "crash-before-send", Provider: "bachs", Leg: "collect", IdempotencyKey: "crash-before-send:collect", SourceRef: "source", DestinationRef: "platform", AmountMinor: 100, Currency: "NGN"}
	_, err = c.Client(db).ProviderMoneyLeg.Create().SetOperationType(intent.OperationType).SetOperationReference(intent.OperationReference).
		SetProvider(intent.Provider).SetLeg(intent.Leg).SetIdempotencyKey(intent.IdempotencyKey).SetSourceRef(intent.SourceRef).
		SetDestinationRef(intent.DestinationRef).SetAmountMinor(intent.AmountMinor).SetCurrency(intent.Currency).SetCreatedAt(now).Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	observer := gatewayMoneyLegObserver{gateway: &PaymentGateway{Container: c}}
	first, err := observer.BeforeMoneyLeg(ctx, intent)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(providerMoneyLegClaimLifetime + time.Second)
	second, err := observer.BeforeMoneyLeg(ctx, intent)
	if err != nil || second == first {
		t.Fatalf("reclaim before submission: first=%d second=%d err=%v", first, second, err)
	}
	if err := observer.BeginMoneyLegSubmission(ctx, intent, first); !errors.Is(err, errProviderMoneyLegClaimed) {
		t.Fatalf("stale worker was not fenced: %v", err)
	}
	if err := observer.BeginMoneyLegSubmission(ctx, intent, second); err != nil {
		t.Fatal(err)
	}
	now = now.Add(providerMoneyLegClaimLifetime + time.Second)
	if _, err := observer.BeforeMoneyLeg(ctx, intent); err == nil {
		t.Fatal("possibly submitted write was reissued")
	}
	leg, err := c.Client(db).ProviderMoneyLeg.Query().Where(providermoneyleg.OperationReference(intent.OperationReference)).Only(ctx)
	if err != nil || leg.Status != providermoneyleg.StatusReconciliationRequired || leg.SubmittedAt == nil {
		t.Fatalf("ambiguous write did not retain reconciliation hold: leg=%+v err=%v", leg, err)
	}
}
