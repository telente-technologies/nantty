package users_test

import (
	"net/http"
	"testing"
	"time"

	creatorservices "nantty/modules/users/src/modules/creatorProgram/services"
)

func TestCreatorAgeUsesCalendarBirthday(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		birthday *time.Time
		years    int
		known    bool
	}{
		{nil, 0, false},
		{timePointer(now.AddDate(0, 0, 1)), 0, false},
		{timePointer(time.Date(2008, 12, 22, 0, 0, 0, 0, time.UTC)), 17, true},
		{timePointer(time.Date(2008, 12, 21, 0, 0, 0, 0, time.UTC)), 18, true},
	} {
		years, known := creatorservices.CreatorAgeYears(test.birthday, now)
		if years != test.years || known != test.known {
			t.Fatalf("birthday %v: got %d %t, want %d %t", test.birthday, years, known, test.years, test.known)
		}
	}
}

func timePointer(value time.Time) *time.Time { return &value }

func TestCreatorEligibilityRequiresAdultBirthday(t *testing.T) {
	harness := startUsersModuleAgainstFreshSchema(t)
	accountID, token := harness.newAccount("creator.underage", "Creator Underage")
	profileID := harness.profileIdOf(token)
	harness.putCreatorMetrics(profileID, 12000, 700, 120000)
	harness.putSignals(profileID, map[string]any{"daysSinceLastViolation": 180})
	birthday := time.Now().UTC().AddDate(-17, 0, 0)
	harness.accounts.SetAccountBirthday(mustParseUuid(accountID), &birthday)
	result := harness.expect("GET", "/api/v1/creators/eligibility", token, nil, http.StatusOK)
	if result["decision"] != "not_eligible" {
		t.Fatalf("underage creator must not be approved or sent to review: %v", result)
	}
}
