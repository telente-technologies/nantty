package paymentstesting

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

func (fake *FakeBachs) routeConnect(request fakeBachsRequest) (int, any) {
	segments := request.segments
	switch {
	case segments[0] == "accounts" && len(segments) == 1 && request.method == http.MethodPost:
		account := &FakeBachsAccount{Id: fake.newId("acct_"), Email: text(request.body["contact_email"]), FirstName: text(request.body["first_name"]), LastName: text(request.body["last_name"]), Balances: map[string]int64{}}
		if account.Email == "" {
			return http.StatusBadRequest, "VALIDATION_ERROR: contact_email is required"
		}
		fake.Accounts[account.Id] = account
		return http.StatusCreated, map[string]any{"id": account.Id, "country": "NG", "entity_type": "individual", "is_active": true}
	case segments[0] == "virtual-accounts":
		return fake.routeVirtualAccounts(request)
	case segments[0] == "reference" && len(segments) == 2 && segments[1] == "banks":
		if fake.NullBankCatalog {
			return http.StatusOK, map[string]any{"country": request.query["country"], "banks": nil}
		}
		return http.StatusOK, map[string]any{"country": request.query["country"], "banks": []map[string]any{{"code": "044", "name": "Access Bank"}, {"code": "058", "name": "GTBank"}, {"code": "090645", "name": "Nombank MFB"}}}
	case segments[0] == "reference" && len(segments) == 2 && segments[1] == "business-structures":
		return http.StatusOK, map[string]any{"items": []map[string]any{{"code": "sole_proprietorship", "name": "Sole proprietorship"}, {"code": "limited_company", "name": "Private limited company"}}}
	case segments[0] == "misc" && strings.Join(segments, "/") == "misc/bank-accounts/resolve":
		number, bank := text(request.body["account_number"]), text(request.body["bank_code"])
		if number == "" || bank == "" || strings.HasPrefix(number, "0000") {
			return http.StatusOK, map[string]any{"resolved": false, "lookup_supported": true, "account_name": nil, "message": "Account not found"}
		}
		name := fake.BankAccountNames[bank+":"+number]
		if name == "" {
			name = "TEMITOPE ADEYEMI"
		}
		return http.StatusOK, map[string]any{"resolved": true, "lookup_supported": true, "account_name": name, "account_number": number}
	case segments[0] == "files" && request.method == http.MethodPost:
		return http.StatusCreated, map[string]any{"id": fake.newId("file_")}
	}
	if segments[0] != "accounts" || len(segments) < 2 {
		return http.StatusNotFound, "NOT_FOUND: Route not found"
	}
	account := fake.Accounts[segments[1]]
	if account == nil || account.Deleted {
		return http.StatusNotFound, "NOT_FOUND: Account not found"
	}
	return fake.routeAccount(request, account)
}

func (fake *FakeBachs) routeAccount(request fakeBachsRequest, account *FakeBachsAccount) (int, any) {
	segments := request.segments
	switch {
	case len(segments) == 2 && request.method == http.MethodGet:
		due := []string{}
		if len(account.Persons) == 0 {
			due = append(due, "representative.bvn")
		}
		return http.StatusOK, map[string]any{"id": account.Id, "is_active": true, "requirements": map[string]any{"currently_due": due, "past_due": []string{}, "errors": []any{}}}
	case len(segments) == 2 && request.method == http.MethodDelete:
		if account.Balances["NGN"] != 0 {
			return http.StatusBadRequest, "ACCOUNT_NOT_CLOSABLE: The account has a balance"
		}
		account.Deleted = true
		return http.StatusOK, map[string]any{"organization_id": account.Id, "closed_at": time.Now().UTC().Format(time.RFC3339)}
	case len(segments) == 3 && segments[2] == "closure-check":
		blockers := []map[string]any{}
		if account.Balances["NGN"] != 0 {
			blockers = append(blockers, map[string]any{"kind": "available_balance", "detail": "The account still holds money"})
		}
		return http.StatusOK, map[string]any{"organization_id": account.Id, "can_close": len(blockers) == 0, "blockers": blockers}
	case len(segments) == 3 && segments[2] == "capabilities":
		status, details := "pending", []map[string]any{}
		if len(account.Persons) > 0 {
			status = "active"
			if strings.HasPrefix(text(account.Persons[0]["bvn"]), fake.RejectedVerificationBvn) {
				status = "restricted"
				details = append(details, map[string]any{"code": "watchlisted", "resolution": "no_resolution", "message": "This BVN needs a manual review before payouts."})
			}
		}
		return http.StatusOK, map[string]any{"items": []map[string]any{{"name": "payouts", "status": status, "requested": true, "status_details": details}, {"name": "virtual_accounts", "status": "active", "requested": true}}}
	case len(segments) == 3 && segments[2] == "persons" && request.method == http.MethodGet:
		persons := account.Persons
		if persons == nil {
			persons = []map[string]any{}
		}
		return http.StatusOK, map[string]any{"items": persons, "total": len(persons)}
	case len(segments) == 3 && segments[2] == "persons" && request.method == http.MethodPost:
		if len(text(request.body["bvn"])) != 11 {
			return http.StatusBadRequest, "VALIDATION_ERROR: Invalid BVN"
		}
		person := map[string]any{"id": fake.newId("per_"), "first_name": request.body["first_name"], "last_name": request.body["last_name"], "bvn": text(request.body["bvn"])}
		account.Persons = append(account.Persons, person)
		return http.StatusCreated, map[string]any{"id": person["id"], "bvn_provided": true}
	case len(segments) == 3 && segments[2] == "account-links":
		return http.StatusOK, map[string]any{"id": fake.newId("acctlink_"), "account": account.Id, "type": "onboarding", "url": "https://connect.bachs.io/onboarding/" + account.Id, "expires_at": time.Now().UTC().Add(10 * time.Minute).Format(time.RFC3339)}
	case len(segments) == 3 && segments[2] == "documents", len(segments) == 5 && segments[4] == "documents":
		return http.StatusCreated, map[string]any{"id": fake.newId("doc_")}
	}
	return http.StatusNotFound, "NOT_FOUND: Route not found"
}

func (fake *FakeBachs) routeVirtualAccounts(request fakeBachsRequest) (int, any) {
	account := fake.Accounts[request.accountId]
	if account == nil || account.Deleted {
		return http.StatusNotFound, "NOT_FOUND: Account not found"
	}
	if account.VirtualAccount == "" {
		if request.method != http.MethodPost {
			return http.StatusNotFound, "NOT_FOUND: No virtual account"
		}
		account.VirtualAccount = fmt.Sprintf("99%08d", fake.nextId%100_000_000)
		fake.nextId++
	}
	return http.StatusOK, map[string]any{
		"id": "va_" + account.Id, "currency": "NGN", "account_number": account.VirtualAccount, "account_name": strings.TrimSpace(account.FirstName + " " + account.LastName),
		"bank_name": "Nombank MFB", "bank_code": "090645", "status": "active", "created_at": time.Now().UTC().Format(time.RFC3339),
	}
}

func (fake *FakeBachs) routeBilling(request fakeBachsRequest) (int, any) {
	segments := request.segments
	switch {
	case segments[0] == "disputes" && len(segments) == 1:
		items := []map[string]any{}
		for _, dispute := range fake.Disputes {
			if request.query["status"] == "" || dispute.Status == request.query["status"] {
				items = append(items, fake.disputeJson(dispute))
			}
		}
		return http.StatusOK, map[string]any{"total": len(items), "items": items}
	case segments[0] == "disputes" && len(segments) >= 2:
		for _, dispute := range fake.Disputes {
			if dispute.Id != segments[1] {
				continue
			}
			if len(segments) == 3 && segments[2] == "submit" {
				dispute.Status = "under_review"
			}
			return http.StatusOK, fake.disputeJson(dispute)
		}
		return http.StatusNotFound, "NOT_FOUND: Dispute not found"
	case segments[0] == "products" && request.method == http.MethodPost:
		id := fake.newId("prod_")
		fake.Products[id] = request.body
		return http.StatusCreated, map[string]any{"id": id, "status": "active"}
	case segments[0] == "subscriptions" && len(segments) == 2 && request.method == http.MethodDelete:
		fake.Subscriptions[segments[1]] = "canceled"
		return http.StatusOK, map[string]any{"id": segments[1], "status": "active", "cancel_at_period_end": true}
	}
	return http.StatusNotFound, "NOT_FOUND: Route not found"
}

func (fake *FakeBachs) disputeJson(dispute *FakeBachsDispute) map[string]any {
	return map[string]any{
		"dispute_id": dispute.Id, "charge_id": dispute.ChargeId, "amount": fakeMajor(dispute.AmountMinor, dispute.Currency), "currency": dispute.Currency,
		"status": dispute.Status, "reason": dispute.Reason, "is_response_editable": dispute.Status == "needs_response",
		"response_deadline_at": time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339),
	}
}
