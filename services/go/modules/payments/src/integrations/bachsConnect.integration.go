package integrations

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"

	"nantty/modules/payments/src/integrations/providerHttp"
	"nantty/modules/payments/src/interfaces"
)

type bachsAccountBody struct {
	ID           string `json:"id"`
	IsActive     *bool  `json:"is_active"`
	Requirements *struct {
		CurrentlyDue        []string `json:"currently_due"`
		PastDue             []string `json:"past_due"`
		PendingVerification []string `json:"pending_verification"`
		Errors              []struct {
			Requirement string  `json:"requirement"`
			Reason      *string `json:"reason"`
		} `json:"errors"`
	} `json:"requirements"`
}

type bachsAccountOwner struct {
	UserId    string
	AccountId string
	Email     string
	FirstName string
	LastName  string
	Country   string
}

func (provider *BachsProvider) ensureConnectedAccount(ctx context.Context, owner bachsAccountOwner) (string, error) {
	country := firstNonEmptyString(strings.ToUpper(owner.Country), "NG")
	payouts := map[string]any{"requested": true}
	if country != "NG" {
		payouts["international"] = true
	}
	if owner.AccountId != "" {
		if !validBachsId(owner.AccountId) {
			return "", errors.New("bachs: invalid connected account id")
		}
		if country != "NG" {
			body := map[string]any{
				"capabilities": map[string]any{"payouts": payouts, "platform_transfers": map[string]any{"requested": true}},
			}
			if err := provider.reader.send(ctx, bachsCall{
				method: http.MethodPost, path: bachsPath("accounts", owner.AccountId), body: body,
				idempotencyKey: "account-international:" + owner.AccountId,
			}, nil); err != nil {
				return "", err
			}
		}
		return owner.AccountId, nil
	}
	if owner.UserId == "" || owner.Email == "" {
		return "", errors.New("bachs: a connected account needs the user and a contact email")
	}
	capabilities := map[string]any{"payouts": payouts, "platform_transfers": map[string]any{"requested": true}}
	if country == "NG" {
		capabilities["ngn_virtual_accounts"] = map[string]any{"requested": true}
	}
	body := map[string]any{
		"contact_email": owner.Email, "country": country, "entity_type": "individual", "dashboard": "none", "capabilities": capabilities,
	}
	if owner.FirstName != "" {
		body["first_name"] = truncate(owner.FirstName, 100)
	}
	if owner.LastName != "" {
		body["last_name"] = truncate(owner.LastName, 100)
	}
	var account bachsAccountBody
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: "/v1/accounts", body: body, idempotencyKey: "account:" + owner.UserId}, &account); err != nil {
		return "", err
	}
	if !validBachsId(account.ID) {
		return "", fmt.Errorf("%w: bachs returned a connected account without an id", interfaces.ErrProviderUnavailable)
	}
	return account.ID, nil
}

func (provider *BachsProvider) RequestPayoutIdentityCheck(ctx context.Context, request interfaces.PayoutIdentityRequest) (string, error) {
	if request.Bvn == "" {
		return "", errors.New("bachs: a payout identity check needs a BVN")
	}
	accountId, err := provider.ensureConnectedAccount(ctx, bachsAccountOwner{
		UserId: request.UserId, AccountId: request.SubjectId, Email: request.Email, FirstName: request.FirstName, LastName: request.LastName, Country: request.Country,
	})
	if err != nil {
		return "", err
	}
	var persons struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := provider.reader.get(ctx, bachsPath("accounts", accountId, "persons"), &persons); err != nil {
		return "", err
	}
	if persons.Items == nil {
		return "", fmt.Errorf("%w: bachs returned no person list", interfaces.ErrProviderUnavailable)
	}
	if (len(persons.Items) > 0 || persons.Total > 0) && !request.RetryExisting {
		return "", fmt.Errorf("%w: bachs cannot confirm or reverify an existing person's BVN", interfaces.ErrCapabilityNotSupported)
	}
	person := map[string]any{
		"first_name": request.FirstName, "last_name": request.LastName, "bvn": request.Bvn, "nationality": firstNonEmptyString(strings.ToUpper(request.Country), "NG"),
		"relationship": map[string]any{"representative": true, "owner": true},
	}
	if request.Email != "" {
		person["email"] = request.Email
	}
	idempotencyKey := request.IdempotencyKey
	if idempotencyKey == "" {
		idempotencyKey = "person:" + accountId
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: bachsPath("accounts", accountId, "persons"), body: person, idempotencyKey: idempotencyKey}, nil); err != nil {
		return "", err
	}
	return accountId, nil
}

func (provider *BachsProvider) CreateOnboardingLink(ctx context.Context, accountId, returnUrl, refreshUrl string) (interfaces.OnboardingLink, error) {
	if !validBachsId(accountId) || returnUrl == "" || refreshUrl == "" {
		return interfaces.OnboardingLink{}, errors.New("bachs: an onboarding link needs the account and both return urls")
	}
	var link struct {
		Account   string  `json:"account"`
		Url       string  `json:"url"`
		ExpiresAt *string `json:"expires_at"`
	}
	body := map[string]any{"type": "onboarding", "return_url": returnUrl, "refresh_url": refreshUrl}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: bachsPath("accounts", accountId, "account-links"), body: body}, &link); err != nil {
		return interfaces.OnboardingLink{}, err
	}
	parsed, err := url.Parse(link.Url)
	if err != nil || parsed.Scheme != "https" || parsed.User != nil || !(parsed.Hostname() == "bachs.io" || strings.HasSuffix(parsed.Hostname(), ".bachs.io")) || (link.Account != "" && link.Account != accountId) {
		return interfaces.OnboardingLink{}, fmt.Errorf("%w: bachs returned an unexpected onboarding link", interfaces.ErrProviderUnavailable)
	}
	return interfaces.OnboardingLink{Url: link.Url, ExpiresAt: bachsTime(link.ExpiresAt)}, nil
}

func (provider *BachsProvider) ReadAccountVerification(ctx context.Context, accountId string) (interfaces.AccountVerification, error) {
	if !validBachsId(accountId) {
		return interfaces.AccountVerification{}, errors.New("bachs: invalid connected account id")
	}
	var account bachsAccountBody
	if err := provider.reader.get(ctx, bachsPath("accounts", accountId), &account); err != nil {
		return interfaces.AccountVerification{}, err
	}
	if account.ID != accountId {
		return interfaces.AccountVerification{}, fmt.Errorf("%w: bachs returned another account", interfaces.ErrProviderUnavailable)
	}
	var capabilities struct {
		Items []struct {
			Name          string `json:"name"`
			Status        string `json:"status"`
			StatusDetails []struct {
				Resolution string  `json:"resolution"`
				Message    *string `json:"message"`
			} `json:"status_details"`
		} `json:"items"`
	}
	if err := provider.reader.get(ctx, bachsPath("accounts", accountId, "capabilities"), &capabilities); err != nil {
		return interfaces.AccountVerification{}, err
	}
	verification := interfaces.AccountVerification{AccountId: accountId, Status: interfaces.AccountVerificationPending}
	if account.Requirements != nil {
		verification.Requirements = append(append([]string{}, account.Requirements.CurrentlyDue...), account.Requirements.PastDue...)
		for _, rejected := range account.Requirements.Errors {
			if rejected.Reason != nil && verification.Reason == "" {
				verification.Reason = truncate(*rejected.Reason, 300)
			}
		}
	}
	payouts := ""
	for _, capability := range capabilities.Items {
		if capability.Name != "payouts" {
			continue
		}
		payouts = capability.Status
		for _, detail := range capability.StatusDetails {
			if detail.Resolution == "no_resolution" {
				verification.Status = interfaces.AccountVerificationRejected
				if detail.Message != nil && verification.Reason == "" {
					verification.Reason = truncate(*detail.Message, 300)
				}
			}
		}
	}
	if account.IsActive != nil && !*account.IsActive {
		verification.Status = interfaces.AccountVerificationRejected
		verification.Reason = firstNonEmptyString(verification.Reason, "The payment account was deactivated.")
	}
	verification.PayoutsEnabled = payouts == "active"
	if verification.Status != interfaces.AccountVerificationRejected && verification.PayoutsEnabled && len(verification.Requirements) == 0 {
		verification.Status = interfaces.AccountVerificationVerified
	}
	if payouts == "unsupported" {
		verification.Status = interfaces.AccountVerificationRejected
		verification.Reason = firstNonEmptyString(verification.Reason, "Payouts are not available for this account.")
	}
	return verification, nil
}

func (provider *BachsProvider) UploadComplianceFile(ctx context.Context, file interfaces.ComplianceFile) (string, error) {
	if !validBachsId(file.AccountId) || len(file.Content) == 0 || len(file.Content) > 10<<20 {
		return "", errors.New("bachs: a compliance file needs the account and content up to 10 MB")
	}
	if file.Purpose != "identity_document" && file.Purpose != "account_requirement" {
		return "", errors.New("bachs: unknown compliance file purpose")
	}
	contentType := strings.ToLower(file.ContentType)
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "application/pdf" {
		return "", errors.New("bachs: compliance files must be JPEG, PNG or PDF")
	}
	var payload bytes.Buffer
	writer := multipart.NewWriter(&payload)
	if err := writer.WriteField("purpose", file.Purpose); err != nil {
		return "", err
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, firstNonEmptyString(file.FileName, "document")))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(file.Content); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	if !provider.reader.configured {
		return "", interfaces.ErrProviderNotConfigured
	}
	headers := http.Header{"Content-Type": {writer.FormDataContentType()}, "X-Account-Id": {file.AccountId}}
	response, err := provider.reader.http.Do(ctx, providerhttp.Request{Method: http.MethodPost, Path: "/v1/files", Body: payload.Bytes(), Headers: headers})
	if err != nil && response.StatusCode == 0 {
		return "", err
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return "", errors.Join(err, &ProviderRequestError{Provider: BachsProviderName, StatusCode: response.StatusCode, Message: "compliance file upload refused"})
	}
	var uploaded struct {
		ID string `json:"id"`
	}
	if decodeErr := decodeBachsJson(response.Body, &uploaded); decodeErr != nil || !validBachsId(uploaded.ID) {
		return "", fmt.Errorf("%w: bachs returned no file id", interfaces.ErrProviderUnavailable)
	}
	return uploaded.ID, nil
}

func (provider *BachsProvider) AttachPersonDocument(ctx context.Context, accountId, personId, fileId string) error {
	if !validBachsId(accountId) || !validBachsId(personId) || !validBachsId(fileId) {
		return errors.New("bachs: attaching a person document needs the account, person and file")
	}
	body := map[string]any{"file": fileId, "document": "secondary_verification"}
	return provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: bachsPath("accounts", accountId, "persons", personId, "documents"), body: body, idempotencyKey: "person-document:" + fileId}, nil)
}

func (provider *BachsProvider) AttachCompanyDocument(ctx context.Context, accountId, document, fileId string) error {
	if !validBachsId(accountId) || !validBachsId(fileId) || document == "" {
		return errors.New("bachs: attaching a company document needs the account, the document slot and the file")
	}
	body := map[string]any{"file": fileId, "document": document}
	return provider.reader.send(ctx, bachsCall{method: http.MethodPost, path: bachsPath("accounts", accountId, "documents"), body: body, idempotencyKey: "company-document:" + fileId}, nil)
}

func (provider *BachsProvider) ListBusinessStructures(ctx context.Context, countryCode string) ([]interfaces.BusinessStructure, error) {
	countryCode = strings.ToUpper(strings.TrimSpace(countryCode))
	if !countryCodePattern.MatchString(countryCode) {
		return nil, interfaces.ErrCurrencyNotSupported
	}
	var response struct {
		Items      []map[string]any `json:"items"`
		Structures []map[string]any `json:"business_structures"`
	}
	if err := provider.reader.send(ctx, bachsCall{method: http.MethodGet, path: "/v1/reference/business-structures", query: url.Values{"country": {countryCode}}}, &response); err != nil {
		return nil, err
	}
	var structures []interfaces.BusinessStructure
	for _, item := range append(response.Items, response.Structures...) {
		code := bachsDetailText(item, "code", "value", "id")
		name := bachsDetailText(item, "name", "label")
		if code != "" && name != "" {
			structures = append(structures, interfaces.BusinessStructure{Code: code, Name: name})
		}
	}
	return structures, nil
}
