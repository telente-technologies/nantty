package submitcreatorapplication

import "nantty/modules/users/src/modules/creatorProgram/services"

func requireVerifiedPayoutForAutoApproval(eligibility services.Eligibility) services.Eligibility {
	return services.ApplyPayoutApprovalPolicy(eligibility)
}
