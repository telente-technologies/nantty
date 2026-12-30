package services

// ApplyPayoutApprovalPolicy prevents automatic approval until payout ownership
// can be established through a trusted binding.
func ApplyPayoutApprovalPolicy(eligibility Eligibility) Eligibility {
	if eligibility.Decision == DecisionAutoApprove {
		eligibility.Decision = DecisionManualReview
		eligibility.DecisionNote = "Your application will be reviewed by our team. Payout account ownership must be verified before payouts are enabled."
	}
	return eligibility
}
