package integrations

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"nantty/modules/payments/src/interfaces"
)

func (provider *BachsProvider) createPayoutOnboardingLink(ctx context.Context, accountID, returnURL, refreshURL string) (interfaces.OnboardingLink, error) {
	if !validBachsId(accountID) || returnURL == "" || refreshURL == "" {
		return interfaces.OnboardingLink{}, errors.New("bachs: onboarding requires an account and return urls")
	}
	person, found, err := provider.accountOwner(ctx, accountID)
	if err != nil {
		return interfaces.OnboardingLink{}, err
	}
	if !found {
		return interfaces.OnboardingLink{}, fmt.Errorf("%w: a unique account owner is required", interfaces.ErrCapabilityNotSupported)
	}
	if person.Verification.Status == "verified" {
		return provider.CreatePayoutDestinationLink(ctx, accountID, returnURL, refreshURL)
	}
	var link struct {
		PersonID string `json:"person_id"`
		Link     string `json:"link"`
	}
	if err := provider.reader.send(ctx, bachsCall{
		method: http.MethodPost, path: bachsPath("accounts", accountID, "persons", person.ID, "identity_link"), accountId: accountID,
	}, &link); err != nil {
		return interfaces.OnboardingLink{}, err
	}
	parsed, err := url.Parse(link.Link)
	if err != nil || link.PersonID != person.ID || parsed.Scheme != "https" || parsed.User != nil || (parsed.Port() != "" && parsed.Port() != "443") ||
		!(parsed.Hostname() == "bachs.io" || strings.HasSuffix(parsed.Hostname(), ".bachs.io")) {
		return interfaces.OnboardingLink{}, fmt.Errorf("%w: bachs returned an unexpected identity link", interfaces.ErrProviderUnavailable)
	}
	return interfaces.OnboardingLink{Url: link.Link}, nil
}
