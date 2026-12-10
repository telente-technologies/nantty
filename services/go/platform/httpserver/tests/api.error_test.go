package httpserver_test

import (
	"errors"
	"io"
	"log/slog"
	. "nantty/platform/httpserver"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestErrorWithDetailsStillMatchesItsSentinel(t *testing.T) {
	sentinel := NewApiError(http.StatusUnprocessableEntity, "WALLET_DAILY_LIMIT", "limit")
	detailed := sentinel.WithDetails(map[string]any{"remainingMinor": 10})
	if !errors.Is(detailed, sentinel) || sentinel.Details != nil || detailed.Details["remainingMinor"] != 10 {
		t.Fatalf("details are copied and the sentinel still matches: %+v", detailed)
	}
	if errors.Is(detailed, NewApiError(http.StatusUnprocessableEntity, "OTHER", "x")) {
		t.Fatal("a different code must not match")
	}
}

func TestWriteErrorResponseExposesRetryAfterForSlowMode(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/lives/live-1/comments", nil)
	recorder := httptest.NewRecorder()
	err := NewApiError(http.StatusTooManyRequests, "SLOW_MODE", "Wait before commenting.").WithDetails(map[string]any{"retryAfterSeconds": 5})

	WriteErrorResponse(recorder, request, slog.New(slog.NewTextHandler(io.Discard, nil)), err)

	if recorder.Code != http.StatusTooManyRequests || recorder.Header().Get("Retry-After") != "5" {
		t.Fatalf("status=%d Retry-After=%q, want 429 and 5", recorder.Code, recorder.Header().Get("Retry-After"))
	}
}
