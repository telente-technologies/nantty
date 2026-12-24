package services_test

import (
	"encoding/json"
	"nantty/modules/admin/src/modules/platformSettings/services"
	"testing"
)

func TestCreatorPayoutScheduleValidation(t *testing.T) {
	definition := services.PlatformSettingDefinitions[services.CreatorPayoutScheduleKey]
	if definition.Validate == nil || definition.WritePermission != "config:revenue" {
		t.Fatal("schedule must require revenue configuration permission")
	}
	for _, tc := range []struct {
		input string
		valid bool
	}{
		{`{"anchorUtc":"","minimumNgnMinor":2000000}`, true},
		{`{"anchorUtc":"2027-01-04","minimumNgnMinor":2000000}`, true},
		{`{"anchorUtc":"2027-02-30","minimumNgnMinor":2000000}`, false},
		{`{"anchorUtc":"2027-01-04T00:00:00Z","minimumNgnMinor":2000000}`, false},
		{`{"anchorUtc":"2027-01-04","forfeit":true}`, false},
	} {
		_, err := definition.Validate(json.RawMessage(tc.input))
		if (err == nil) != tc.valid {
			t.Errorf("%s: %v", tc.input, err)
		}
	}
}
