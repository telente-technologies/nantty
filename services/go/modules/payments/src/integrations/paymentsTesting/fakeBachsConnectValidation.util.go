package paymentstesting

import (
	"net/mail"
	"strings"
)

func validateFakeBachsCapabilities(body map[string]any, country string) string {
	if _, exists := body["configuration"]; exists {
		return "configuration_not_used: send top-level capabilities"
	}
	responsibilities, _ := body["responsibilities"].(map[string]any)
	if _, exists := responsibilities["requirements"]; exists {
		return "VALIDATION_ERROR: requirements collector is read-only"
	}
	losses, _ := responsibilities["losses"].(map[string]any)
	fees, _ := responsibilities["fees"].(map[string]any)
	if losses["collector"] == "platform" && fees["collector"] != "platform" {
		return "platform_losses_need_platform_fees: platform losses require platform fees"
	}
	capabilities, _ := body["capabilities"].(map[string]any)
	for name, value := range capabilities {
		switch name {
		case "card_collection", "ngn_card_collection", "bank_transfer", "mobile_money", "crypto", "transfers", "virtual_accounts":
			return "capability_renamed: use the current Connect capability name"
		case "usd_card_payments", "ngn_card_payments", "ngn_bank_transfer_payments", "mobile_money_payments", "crypto_payments", "payouts", "platform_transfers":
		case "ngn_virtual_accounts":
			if country != "NG" {
				return "unsupported_country: NGN virtual accounts are Nigeria only"
			}
		default:
			return "unknown_capability: " + name
		}
		options, ok := value.(map[string]any)
		if !ok {
			return "VALIDATION_ERROR: capability options must be an object"
		}
		if _, exists := options["international"]; exists && name != "payouts" {
			return "capability_option_not_supported: international is only supported on payouts"
		}
	}
	return ""
}

func validateFakeBachsEmail(value any) string {
	email := text(value)
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "VALIDATION_ERROR: a contact email is required"
	}
	if strings.Contains(strings.SplitN(email, "@", 2)[0], "+") {
		return "email_not_persons_own: an alias is not accepted"
	}
	return ""
}

func validateFakeBachsPerson(body map[string]any, country string) string {
	for key := range body {
		switch key {
		case "first_name", "last_name", "dob", "address", "phone", "email", "nationality", "bvn", "relationship":
		default:
			return "VALIDATION_ERROR: unknown person field " + key
		}
	}
	if email, exists := body["email"]; exists {
		if problem := validateFakeBachsEmail(email); problem != "" {
			return problem
		}
	}
	if bvn := text(body["bvn"]); bvn != "" {
		nationality := text(body["nationality"])
		if nationality == "" {
			nationality = country
		}
		if nationality != "NG" || len(bvn) != 11 || strings.Trim(bvn, "0123456789") != "" {
			return "VALIDATION_ERROR: a BVN must be eleven digits for a Nigerian person"
		}
	}
	relationship, _ := body["relationship"].(map[string]any)
	for role := range relationship {
		if role != "representative" && role != "owner" && role != "director" {
			return "VALIDATION_ERROR: unknown person relationship " + role
		}
	}
	return ""
}
