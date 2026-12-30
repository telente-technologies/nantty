package creators_test

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"nantty/modules/creators/src/repositories"
	ledgerconstants "nantty/modules/ledger/src/constants"
	"nantty/platform/staffauth"
	"net/http"
	"testing"
)

func TestStaffCannotGrantCreatorMembershipWithoutPersonalApproval(t *testing.T) {
	h := startHttpHarness(t, repositories.StaticCreatorsDirectory{})
	user := uuid.NewString()
	staff := h.tokens.StaffTokens(uuid.NewString(), ledgerconstants.PermissionManageCreators)
	headers := http.Header{staffauth.StepUpHeader: {staff.StepUpToken}}
	path := "/api/v1/admin/creators/" + user + "/program"
	body := map[string]any{"tierId": "starter", "status": "approved"}
	if status, _ := h.call(http.MethodPut, path, staff.AccessToken, "", body, headers); status != http.StatusForbidden {
		t.Fatalf("missing application: %d", status)
	}
	table := pgx.Identifier{h.module.Program.Container.Settings.UsersSchema, "profiles"}.Sanitize()
	if _, err := h.database.Exec("INSERT INTO "+table+" (account_id,kind,creator_status,status) VALUES ($1,'business','approved','active')", user); err != nil {
		t.Fatal(err)
	}
	if status, _ := h.call(http.MethodPut, path, staff.AccessToken, "", body, headers); status != http.StatusForbidden {
		t.Fatalf("business profile: %d", status)
	}
	if _, err := h.database.Exec("UPDATE "+table+" SET kind='personal',creator_status='pending' WHERE account_id=$1", user); err != nil {
		t.Fatal(err)
	}
	if status, _ := h.call(http.MethodPut, path, staff.AccessToken, "", body, headers); status != http.StatusForbidden {
		t.Fatalf("pending application: %d", status)
	}
	if _, err := h.database.Exec("UPDATE "+table+" SET creator_status='approved' WHERE account_id=$1", user); err != nil {
		t.Fatal(err)
	}
	if status, _ := h.call(http.MethodPut, path, staff.AccessToken, "", body, headers); status != http.StatusOK {
		t.Fatalf("approved personal application: %d", status)
	}
}

func TestAutomaticEnrollmentIgnoresRevokedApproval(t *testing.T) {
	h := startHttpHarness(t, repositories.StaticCreatorsDirectory{})
	user := uuid.NewString()
	h.approvePersonalProfile(user)
	table := pgx.Identifier{h.module.Program.Container.Settings.UsersSchema, "profiles"}.Sanitize()
	if _, err := h.database.Exec("UPDATE "+table+" SET creator_status='rejected' WHERE account_id=$1", user); err != nil {
		t.Fatal(err)
	}
	if err := h.module.Program.EnrollApprovedCreatorInDefaultTier(context.Background(), user); err != nil {
		t.Fatal(err)
	}
	if member, err := h.module.Program.FindMembership(context.Background(), user); err != nil || member != nil {
		t.Fatalf("revoked approval enrolled: %+v %v", member, err)
	}
	if _, err := h.database.Exec("UPDATE "+table+" SET creator_status='approved' WHERE account_id=$1", user); err != nil {
		t.Fatal(err)
	}
	if err := h.module.Program.EnrollApprovedCreatorInDefaultTier(context.Background(), user); err != nil {
		t.Fatal(err)
	}
	if member, err := h.module.Program.FindMembership(context.Background(), user); err != nil || member == nil {
		t.Fatalf("approved creator not enrolled: %+v %v", member, err)
	}
}
