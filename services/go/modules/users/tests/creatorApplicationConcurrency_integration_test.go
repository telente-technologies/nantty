package users_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"nantty/modules/users/src/generated/ent/creatorapplication"
)

func TestConcurrentCreatorApplications(t *testing.T) {
	for _, sameKey := range []bool{false, true} {
		name := "different keys"
		if sameKey {
			name = "same key"
		}
		t.Run(name, func(t *testing.T) {
			harness := startUsersModuleAgainstFreshSchema(t)
			account, token := harness.newAccount("creator.concurrent", "Concurrent Creator")
			profileID := harness.profileIdOf(token)
			harness.putCreatorMetrics(profileID, 12000, 700, 120000)
			standing := map[string]any{
				"daysSinceLastViolation": 400, "fraudScore": 10, "riskScore": 10, "borderlineContent": false,
				"creatorStandingSnapshotId": uuid.NewString(), "creatorStandingSource": "moderation_creator_standing_v2",
				"creatorStandingAsOf": time.Now().UTC().Format(time.RFC3339Nano),
			}
			harness.expect("PUT", "/api/v1/internal/profiles/"+profileID+"/signals", "", standing, http.StatusNoContent,
				"X-Internal-Token", strings.Repeat("u", 32), "X-Creator-Standing-Token", strings.Repeat("s", 32))
			body := map[string]any{"contentCategories": []string{"education"}, "payoutAccountId": "pa_1", "acceptedCreatorTermsVersion": "1"}
			var wg sync.WaitGroup
			start := make(chan struct{})
			var statuses [2]int
			for i := range statuses {
				wg.Add(1)
				go func(i int) {
					defer wg.Done()
					key := "creator-concurrent-key-0001"
					if i == 1 && !sameKey {
						key = "creator-concurrent-key-0002"
					}
					<-start
					statuses[i], _ = harness.call("POST", "/api/v1/creators/applications", token, body, "Idempotency-Key", key)
				}(i)
			}
			close(start)
			wg.Wait()
			created, conflicts := 0, 0
			for _, status := range statuses {
				if status == http.StatusCreated {
					created++
				}
				if status == http.StatusConflict {
					conflicts++
				}
			}
			if sameKey && created != 2 || !sameKey && (created != 1 || conflicts != 1) {
				t.Fatalf("unexpected concurrent responses: %v", statuses)
			}
			count, err := harness.module.Container().Client.CreatorApplication.Query().Where(creatorapplication.AccountID(mustParseUuid(account))).Count(context.Background())
			if err != nil || count != 1 {
				t.Fatalf("expected one application, count=%d err=%v", count, err)
			}
		})
	}
}
