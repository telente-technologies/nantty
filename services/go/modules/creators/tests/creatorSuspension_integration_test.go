package creators_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"nantty/modules/creators/src/repositories"
	ledgerconstants "nantty/modules/ledger/src/constants"
	"nantty/platform/staffauth"
)

func TestSuspensionRecordsAReasonAndAViolation(t *testing.T) {
	creator := uuid.NewString()
	harness := startHttpHarness(t, repositories.StaticCreatorsDirectory{})
	harness.makeCreator(creator, "starter")
	staff := harness.tokens.StaffTokens(uuid.NewString(), ledgerconstants.PermissionManageCreators)
	headers := http.Header{staffauth.StepUpHeader: {staff.StepUpToken}}
	path := "/api/v1/admin/creators/" + creator + "/program"
	if status, _ := harness.call(http.MethodPut, path, staff.AccessToken, "", map[string]any{"tierId": "starter", "status": "suspended"}, headers); status != http.StatusBadRequest {
		t.Fatalf("a suspension needs a reason: %d", status)
	}
	status, member := harness.call(http.MethodPut, path, staff.AccessToken, "", map[string]any{"tierId": "starter", "status": "suspended", "reason": "Fake giveaways"}, headers)
	if status != http.StatusOK || member["suspensionReason"] != "Fake giveaways" || member["suspendedAt"] == nil {
		t.Fatalf("suspend: %d %v", status, member)
	}
	_, violations := harness.call(http.MethodGet, "/api/v1/admin/creators/"+creator+"/violations", staff.AccessToken, "", nil)
	if len(violations["data"].([]any)) != 1 {
		t.Fatalf("violations: %v", violations)
	}
	if _, me := harness.call(http.MethodGet, "/api/v1/creators/me", harness.tokens.UserAccessToken(creator), "", nil); me["status"] != "suspended" || me["canGoLive"] != false || me["recentViolations"] != float64(1) {
		t.Fatalf("me while suspended: %v", me)
	}
	if _, reinstated := harness.call(http.MethodPut, path, staff.AccessToken, "", map[string]any{"tierId": "starter", "status": "approved"}, headers); reinstated["suspensionReason"] != "" {
		t.Fatalf("reinstated: %v", reinstated)
	}
}
