package users_test

import (
	"testing"

	service "nantty/modules/users/src/modules/creatorProgram/services"
)

func TestCreatorRequirementProgress(t *testing.T) {
	for _, tc := range []struct {
		name             string
		current, target  int
		available, met   bool
		value, remaining int
	}{
		{"below", 99, 100, true, false, 99, 1},
		{"equal", 100, 100, true, true, 100, 0},
		{"above", 101, 100, true, true, 101, 0},
		{"unavailable", 999, 100, false, false, 0, 0},
		{"unavailable zero target", 0, 0, false, false, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			row := service.NewCreatorRequirement("real_followers", "Followers", tc.current, tc.target, tc.available, "analytics", "")
			if row.Met != tc.met || row.CurrentValue != tc.value || row.Remaining != tc.remaining || row.RequiredValue != tc.target || row.Available != tc.available {
				t.Fatalf("unexpected requirement: %+v", row)
			}
		})
	}
}
