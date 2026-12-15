package payments_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"nantty/modules/payments/src/integrations"
	paymentstesting "nantty/modules/payments/src/integrations/paymentsTesting"
	"nantty/modules/payments/src/modules/gateway/services"
)

type blockedAccountTransport struct {
	started chan struct{}
	release chan struct{}
}

func (transport *blockedAccountTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := http.DefaultTransport.RoundTrip(request)
	if request.Method == http.MethodPost && strings.HasPrefix(request.URL.Path, "/v1/accounts") && !strings.Contains(request.URL.Path, "/persons") {
		close(transport.started)
		<-transport.release
	}
	return response, err
}

func TestCountryRestoreRejectsInFlightPayoutOwner(t *testing.T) {
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	user := uuid.NewString()
	harness.OnboardConnectedAccount(user, true)
	if _, err := harness.Database.Exec(`INSERT INTO "`+harness.UsersSchema+`".verification_cases (account_id, status, liveness_result, face_match_result) VALUES ($1, 'approved', 'passed', 'passed')`, user); err != nil {
		t.Fatal(err)
	}
	transport := &blockedAccountTransport{started: make(chan struct{}), release: make(chan struct{})}
	settings := harness.Bachs.Settings()
	settings.HttpClient = &http.Client{Transport: transport, Timeout: 20 * time.Second}
	provider, err := integrations.NewBachsProvider(settings)
	if err != nil {
		t.Fatal(err)
	}
	container := harness.Payments.Application.Container
	container.Providers[container.Settings.DefaultProvider] = provider
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := harness.Payments.Application.Gateway.CreatePayoutDestinationLink(ctx, user)
		done <- err
	}()
	select {
	case <-transport.started:
	case err := <-done:
		t.Fatalf("provider call did not start: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	for _, country := range []string{"GH", "NG"} {
		if _, err := harness.Database.Exec("UPDATE "+pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()+" SET country_code = $2 WHERE account_id = $1::uuid", user, country); err != nil {
			close(transport.release)
			t.Fatal(err)
		}
	}
	close(transport.release)
	if err := <-done; !errors.Is(err, services.ErrVerificationRequired) {
		t.Fatalf("changed payout owner was not rejected: %v", err)
	}
}
