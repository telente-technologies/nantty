package users_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCreatorStandingRequiresCompleteRiskEvidence(t *testing.T) {
	harness := startUsersModuleAgainstFreshSchema(t)
	_, token := harness.newAccount("creator.risk-evidence", "Creator Risk")
	profileId := harness.profileIdOf(token)
	harness.putCreatorMetrics(profileId, 12000, 700, 120000)
	headers := []string{"X-Internal-Token", strings.Repeat("u", 32), "X-Creator-Standing-Token", strings.Repeat("s", 32)}
	input := map[string]any{"daysSinceLastViolation": 180, "creatorStandingSnapshotId": uuid.NewString(), "creatorStandingSource": "moderation_creator_standing_v2", "creatorStandingAsOf": time.Now().UTC().Format(time.RFC3339Nano)}
	harness.expect("PUT", "/api/v1/internal/profiles/"+profileId+"/signals", "", input, http.StatusUnprocessableEntity, headers...)
	input["fraudScore"], input["riskScore"], input["borderlineContent"] = 10, 101, false
	harness.expect("PUT", "/api/v1/internal/profiles/"+profileId+"/signals", "", input, http.StatusUnprocessableEntity, headers...)
	input["riskScore"] = 10
	harness.expect("PUT", "/api/v1/internal/profiles/"+profileId+"/signals", "", input, http.StatusNoContent, headers...)
	var fraud, risk int
	var borderline bool
	if err := harness.module.Container().Database.QueryRowContext(context.Background(), "SELECT fraud_score, risk_score, borderline_content FROM creator_policy_standing_snapshots WHERE snapshot_id = $1", input["creatorStandingSnapshotId"]).Scan(&fraud, &risk, &borderline); err != nil || fraud != 10 || risk != 10 || borderline {
		t.Fatalf("risk snapshot not recorded: %d %d %t %v", fraud, risk, borderline, err)
	}
	identityOnly := map[string]any{"idVerified": true}
	harness.expect("PUT", "/api/v1/internal/profiles/"+profileId+"/signals", "", identityOnly, http.StatusUnprocessableEntity, headers...)
	input["idVerified"] = true
	harness.expect("PUT", "/api/v1/internal/profiles/"+profileId+"/signals", "", input, http.StatusConflict, headers...)
	input["fraudScore"] = 11
	harness.expect("PUT", "/api/v1/internal/profiles/"+profileId+"/signals", "", input, http.StatusConflict, headers...)
}

func TestCreatorSnapshotsRejectNilUUIDAndAcceptEquivalentUUIDReplay(t *testing.T) {
	harness := startUsersModuleAgainstFreshSchema(t)
	_, token := harness.newAccount("creator.nil-snapshot", "Creator Nil Snapshot")
	profileID := harness.profileIdOf(token)
	headers := []string{"X-Internal-Token", strings.Repeat("u", 32), "X-Creator-Standing-Token", strings.Repeat("s", 32), "X-Creator-Metrics-Token", strings.Repeat("c", 32)}
	path := "/api/v1/internal/profiles/" + profileID + "/signals"
	now := time.Now().UTC().Format(time.RFC3339Nano)
	input := map[string]any{
		"realFollowers": 12000, "verifiedFollowers": 700, "qualifyingImpressionsLast30Days": 120000,
		"originalPostsLast60Days": 12, "source": "analytics_creator_eligibility_v1",
		"creatorMetricsSnapshotId": uuid.Nil.String(), "creatorMetricsAsOf": now,
	}
	harness.expect("PUT", path, "", input, http.StatusUnprocessableEntity, headers...)
	input["creatorMetricsSnapshotId"] = uuid.NewString()
	harness.expect("PUT", path, "", input, http.StatusNoContent, headers...)
	input["creatorMetricsSnapshotId"] = strings.ToUpper(input["creatorMetricsSnapshotId"].(string))
	harness.expect("PUT", path, "", input, http.StatusNoContent, headers...)

	standing := map[string]any{
		"daysSinceLastViolation": 180, "fraudScore": 0, "riskScore": 0, "borderlineContent": false,
		"creatorStandingSource": "moderation_creator_standing_v2", "creatorStandingAsOf": now,
		"creatorStandingSnapshotId": uuid.Nil.String(),
	}
	harness.expect("PUT", path, "", standing, http.StatusUnprocessableEntity, headers...)
	standing["creatorStandingSnapshotId"] = uuid.NewString()
	harness.expect("PUT", path, "", standing, http.StatusNoContent, headers...)
	standing["creatorStandingSnapshotId"] = strings.ToUpper(standing["creatorStandingSnapshotId"].(string))
	harness.expect("PUT", path, "", standing, http.StatusNoContent, headers...)
}
