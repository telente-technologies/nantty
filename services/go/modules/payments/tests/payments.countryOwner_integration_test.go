package payments_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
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
	once    sync.Once
}

func (transport *blockedAccountTransport) unblock() {
	transport.once.Do(func() { close(transport.release) })
}

func (transport *blockedAccountTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := http.DefaultTransport.RoundTrip(request)
	if err == nil && request.Method == http.MethodPost && strings.HasPrefix(request.URL.Path, "/v1/accounts") && !strings.Contains(request.URL.Path, "/persons") {
		close(transport.started)
		select {
		case <-transport.release:
		case <-request.Context().Done():
			response.Body.Close()
			return nil, request.Context().Err()
		}
	}
	return response, err
}

func TestBlockedAccountTransportCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	transport := &blockedAccountTransport{started: make(chan struct{}), release: make(chan struct{})}
	defer transport.unblock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/v1/accounts", nil)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		response, err := transport.RoundTrip(request)
		if response != nil {
			response.Body.Close()
			done <- errors.New("unexpected response after cancellation")
			return
		}
		done <- err
	}()
	select {
	case <-transport.started:
		cancel()
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("transport did not stop after cancellation")
	}
}

func TestCountryRestoreRejectsInFlightPayoutOwner(t *testing.T) {
	harness := paymentstesting.StartMoneyHarnessWithPayments(t, nil)
	user := uuid.NewString()
	harness.OnboardConnectedAccount(user, true)
	if _, err := harness.Database.Exec(`INSERT INTO "`+harness.UsersSchema+`".verification_cases (account_id, status, liveness_result, face_match_result) VALUES ($1, 'approved', 'passed', 'passed')`, user); err != nil {
		t.Fatal(err)
	}
	transport := &blockedAccountTransport{started: make(chan struct{}), release: make(chan struct{})}
	t.Cleanup(transport.unblock)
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
		defer close(done)
		_, err := harness.Payments.Application.Gateway.CreatePayoutDestinationLink(ctx, user)
		done <- err
	}()
	t.Cleanup(func() {
		transport.unblock()
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("payout request did not stop after cancellation")
		}
	})
	select {
	case <-transport.started:
	case err := <-done:
		t.Fatalf("provider call did not start: %v", err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	for _, country := range []string{"GH", "NG"} {
		if _, err := harness.Database.Exec("UPDATE "+pgx.Identifier{harness.UsersSchema, "profiles"}.Sanitize()+" SET country_code = $2 WHERE account_id = $1::uuid", user, country); err != nil {
			t.Fatal(err)
		}
	}
	transport.unblock()
	select {
	case err := <-done:
		if !errors.Is(err, services.ErrVerificationRequired) {
			t.Fatalf("changed payout owner was not rejected: %v", err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}
