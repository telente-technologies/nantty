package ads_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"nantty/modules/ads/src/services"
)

type strictPolicySettings struct {
	values map[string]json.RawMessage
	fail   string
}

func (s strictPolicySettings) ReadValue(keyContext context.Context, key string) (json.RawMessage, bool) {
	value, found := s.values[key]
	return value, found
}

func (s strictPolicySettings) ReadValueStrict(ctx context.Context, key string) (json.RawMessage, bool, error) {
	if key == s.fail {
		return nil, false, errors.New("settings unavailable")
	}
	value, found := s.values[key]
	return value, found, nil
}

func TestCreatorMonetizationPolicyRejectsUnavailableOrInvalidSettings(t *testing.T) {
	for _, key := range []string{services.RevenueSettingKey, services.MonetizationSettingKey} {
		source := services.PolicySource{Settings: strictPolicySettings{fail: key}}
		if _, _, err := source.VerifiedCreatorMonetizationPolicy(context.Background()); err == nil {
			t.Fatalf("expected %s lookup failure", key)
		}
	}
	source := services.PolicySource{Settings: strictPolicySettings{values: map[string]json.RawMessage{
		services.RevenueSettingKey:      json.RawMessage(`{"creatorAdShareBasisPoints":4000}`),
		services.MonetizationSettingKey: json.RawMessage(`{"rows":[{"id":"original","multiplierBps":10000,"active":true}]}`),
	}}}
	rows, share, err := source.VerifiedCreatorMonetizationPolicy(context.Background())
	if err != nil || share != 4000 || len(rows) != 1 || rows[0].CreatorShareBps != 4000 {
		t.Fatalf("unexpected verified policy: %v %d %v", rows, share, err)
	}
	source.Settings = strictPolicySettings{values: map[string]json.RawMessage{
		services.RevenueSettingKey: json.RawMessage(`{"creatorAdShareBasisPoints":10001}`),
	}}
	if _, _, err := source.VerifiedCreatorMonetizationPolicy(context.Background()); err == nil {
		t.Fatal("invalid revenue share must be rejected")
	}
}
