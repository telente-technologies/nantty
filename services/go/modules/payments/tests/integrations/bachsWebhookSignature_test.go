package integrations_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"nantty/modules/payments/src/integrations"
	"nantty/modules/payments/src/interfaces"
)

func bachsSignature(body []byte, secret, timestamp string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestamp + "."))
	_, _ = mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestBachsSignatureAuthenticatesRawBytesAndRotation(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	body := []byte("{ \"id\": \"evt_1\" }\n")
	timestamp := strconv.FormatInt(now.Unix(), 10)
	signature := bachsSignature(body, "current-secret", timestamp)
	headers := http.Header{}
	headers.Set("X-Bachs-Timestamp", timestamp)
	headers.Set("X-Bachs-Signature", signature)
	if err := integrations.VerifyBachsWebhookSignature(body, headers, "current-secret", now); err != nil {
		t.Fatal(err)
	}
	if err := integrations.VerifyBachsWebhookSignature(body, headers, "wrong-secret", now); !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
		t.Fatalf("the wrong endpoint secret must not authenticate: %v", err)
	}
	if err := integrations.VerifyBachsWebhookSignature([]byte(`{"id":"evt_1"}`), headers, "current-secret", now); !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
		t.Fatalf("rewriting JSON must invalidate the signature: %v", err)
	}
	headers.Set("X-Bachs-Signature-V2", "t="+timestamp+",v1="+bachsSignature(body, "retiring-secret", timestamp)+",v1="+signature)
	if err := integrations.VerifyBachsWebhookSignature(body, headers, "current-secret", now); err != nil {
		t.Fatalf("one valid rotation signature should authenticate: %v", err)
	}
	headers.Del("X-Bachs-Timestamp")
	headers.Del("X-Bachs-Signature")
	if err := integrations.VerifyBachsWebhookSignature(body, headers, "current-secret", now); err != nil {
		t.Fatalf("the versioned header carries its timestamp: %v", err)
	}
}

func TestBachsSignatureEnforcesTheFiveMinuteWindow(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	body := []byte(`{"id":"evt_1"}`)
	for _, seconds := range []int64{-301, -300, 300, 301} {
		t.Run(strconv.FormatInt(seconds, 10), func(t *testing.T) {
			timestamp := strconv.FormatInt(now.Unix()+seconds, 10)
			headers := http.Header{}
			headers.Set("X-Bachs-Timestamp", timestamp)
			headers.Set("X-Bachs-Signature", bachsSignature(body, "secret", timestamp))
			err := integrations.VerifyBachsWebhookSignature(body, headers, "secret", now)
			if seconds == -300 || seconds == 300 {
				if err != nil {
					t.Fatalf("the documented boundary should authenticate: %v", err)
				}
			} else if !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
				t.Fatalf("delivery outside the tolerance must be rejected: %v", err)
			}
		})
	}
}

func TestBachsSignatureRejectsMalformedHeadersWithoutDowngrading(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	body := []byte(`{"id":"evt_1"}`)
	timestamp := strconv.FormatInt(now.Unix(), 10)
	signature := bachsSignature(body, "secret", timestamp)
	for _, versioned := range []string{
		"",
		"t=" + timestamp + ",v1=bad",
		"t=" + timestamp + ",t=" + timestamp + ",v1=" + signature,
		"t=9223372036854775807,v1=" + signature,
		"t=+1800000000,v1=" + signature,
		"t=1800000001,v1=" + signature,
		"v1=" + signature,
		"t=" + timestamp + ",v1=",
	} {
		headers := http.Header{}
		headers.Set("X-Bachs-Timestamp", timestamp)
		headers.Set("X-Bachs-Signature", signature)
		headers.Set("X-Bachs-Signature-V2", versioned)
		if err := integrations.VerifyBachsWebhookSignature(body, headers, "secret", now); !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
			t.Fatalf("invalid V2 must not fall back to valid legacy headers (%s): %v", versioned, err)
		}
	}
	headers := http.Header{}
	headers.Set("X-Bachs-Timestamp", timestamp)
	headers.Set("X-Bachs-Signature", signature)
	headers.Add("X-Bachs-Timestamp", timestamp)
	if err := integrations.VerifyBachsWebhookSignature(body, headers, "secret", now); !errors.Is(err, interfaces.ErrInvalidWebhookSignature) {
		t.Fatalf("duplicate timestamp headers must be rejected: %v", err)
	}
	headers = http.Header{}
	if err := integrations.VerifyBachsWebhookSignature(body, headers, "", now); !errors.Is(err, interfaces.ErrProviderNotConfigured) {
		t.Fatalf("missing configuration must fail closed: %v", err)
	}
}
