package integrations

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"nantty/platform/money"
)

func decodeBachsJson(body []byte, destination any) error {
	return json.Unmarshal(body, destination)
}

func isBachsNotFound(err error) bool {
	var requestError *ProviderRequestError
	return errors.As(err, &requestError) && requestError.StatusCode == http.StatusNotFound
}

func bachsOptionalAmount(value *string, currency string) (*int64, error) {
	if value == nil {
		return nil, nil
	}
	amount, err := bachsAmount(*value, currency)
	if err != nil {
		return nil, err
	}
	return &amount, nil
}

func bachsAmount(value, currency string) (int64, error) {
	if strings.TrimSpace(value) != value || strings.Contains(value, ",") {
		return 0, money.ErrInvalidDecimalAmount
	}
	return money.ParseMajorUnits(value, currency)
}

func bachsDecimal(amountMinor int64, currency string) (string, error) {
	if amountMinor <= 0 {
		return "", errors.New("bachs: amounts must be positive")
	}
	return money.FormatMajorUnits(amountMinor, currency)
}

func bachsTime(raw *string) *time.Time {
	if raw == nil || *raw == "" {
		return nil
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999-07:00", "2006-01-02"} {
		if parsed, err := time.Parse(layout, *raw); err == nil {
			parsed = parsed.UTC()
			return &parsed
		}
	}
	return nil
}

func validBachsId(id string) bool {
	return bachsPaymentIDPattern.MatchString(id)
}

func bachsPath(segments ...string) string {
	escaped := make([]string, len(segments))
	for index, segment := range segments {
		escaped[index] = url.PathEscape(segment)
	}
	return "/v1/" + strings.Join(escaped, "/")
}
