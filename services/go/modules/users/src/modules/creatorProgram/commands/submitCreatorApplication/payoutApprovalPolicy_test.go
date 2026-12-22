package submitcreatorapplication

import (
	"testing"

	"nantty/modules/users/src/modules/creatorProgram/services"
)

func TestUnverifiedPayoutCannotAuthorizeAutomaticApproval(t *testing.T) {
	for _, tc := range []struct {
		name     string
		decision string
		want     string
	}{
		{"eligible with any submitted ID", services.DecisionAutoApprove, services.DecisionManualReview},
		{"already requires review", services.DecisionManualReview, services.DecisionManualReview},
		{"ineligible", services.DecisionNotEligible, services.DecisionNotEligible},
		{"unavailable", services.DecisionUnavailable, services.DecisionUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := services.Eligibility{Eligible: true, Decision: tc.decision, DecisionNote: "original"}
			got := requireVerifiedPayoutForAutoApproval(input)
			if got.Decision != tc.want {
				t.Fatalf("decision = %q, want %q", got.Decision, tc.want)
			}
			if tc.decision != services.DecisionAutoApprove && got.DecisionNote != input.DecisionNote {
				t.Fatal("unrelated decision note changed")
			}
			if tc.decision == services.DecisionAutoApprove && got.DecisionNote == input.DecisionNote {
				t.Fatal("review note must explain the decision")
			}
		})
	}
}
