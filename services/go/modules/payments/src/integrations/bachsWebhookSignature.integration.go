package integrations

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	"nantty/modules/payments/src/interfaces"
)

// VerifyBachsWebhookSignature checks authentication only; it never credits money.
func VerifyBachsWebhookSignature(rawBody []byte, headers http.Header, secret string, now time.Time) error {
	if secret == "" {
		return interfaces.ErrProviderNotConfigured
	}
	for _, name := range []string{"X-Bachs-Timestamp", "X-Bachs-Signature", "X-Bachs-Signature-V2"} {
		if len(headers.Values(name)) > 1 {
			return interfaces.ErrInvalidWebhookSignature
		}
	}
	timestampText := headers.Get("X-Bachs-Timestamp")
	signatures := []string{headers.Get("X-Bachs-Signature")}
	if versionedValues := headers.Values("X-Bachs-Signature-V2"); len(versionedValues) != 0 {
		var versionedTimestamp string
		signatures = nil
		for _, part := range strings.Split(versionedValues[0], ",") {
			key, value, found := strings.Cut(strings.TrimSpace(part), "=")
			if !found || value == "" {
				return interfaces.ErrInvalidWebhookSignature
			}
			switch key {
			case "t":
				if versionedTimestamp != "" {
					return interfaces.ErrInvalidWebhookSignature
				}
				versionedTimestamp = value
			case "v1":
				signatures = append(signatures, value)
			default:
				return interfaces.ErrInvalidWebhookSignature
			}
		}
		if timestampText != "" && timestampText != versionedTimestamp {
			return interfaces.ErrInvalidWebhookSignature
		}
		timestampText = versionedTimestamp
	}
	if timestampText == "" || len(signatures) == 0 || len(signatures) > 8 {
		return interfaces.ErrInvalidWebhookSignature
	}
	for _, digit := range timestampText {
		if digit < '0' || digit > '9' {
			return interfaces.ErrInvalidWebhookSignature
		}
	}
	timestamp, err := strconv.ParseInt(timestampText, 10, 64)
	if err != nil || timestamp < now.Add(-5*time.Minute).Unix() || timestamp > now.Add(5*time.Minute).Unix() {
		return interfaces.ErrInvalidWebhookSignature
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(timestampText + "."))
	_, _ = mac.Write(rawBody)
	expected := mac.Sum(nil)
	for _, signature := range signatures {
		if len(signature) != hex.EncodedLen(sha256.Size) {
			continue
		}
		actual, decodeErr := hex.DecodeString(signature)
		if decodeErr == nil && hmac.Equal(actual, expected) {
			return nil
		}
	}
	return interfaces.ErrInvalidWebhookSignature
}
