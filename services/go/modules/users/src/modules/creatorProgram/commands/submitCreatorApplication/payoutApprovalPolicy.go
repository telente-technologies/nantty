package submitcreatorapplication

import "nantty/modules/users/src/modules/creatorProgram/services"

// A submitted payout account ID cannot establish ownership. Until a trusted
// binding is available, eligible applications require staff review.
func requireVerifiedPayoutForAutoApproval(eligibility services.Eligibility) services.Eligibility {
	if eligibility.Decision == services.DecisionAutoApprove {
		eligibility.Decision = services.DecisionManualReview
		eligibility.DecisionNote = "Your application will be reviewed by our team. Payout account ownership must be verified before payouts are enabled."
	}
	return eligibility
}
