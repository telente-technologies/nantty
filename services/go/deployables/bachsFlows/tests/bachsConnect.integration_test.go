package bachsflows

import (
	"context"
	"errors"
	"strings"
	"testing"

	paymentservices "nantty/modules/payments/src/modules/gateway/services"
)

func TestBachsConnectUsesVerifiedUserContactAndReusesAccountForWallet(t *testing.T) {
	harness := startFlowHarness(t)
	user := harness.newUser("NG")
	harness.verifyToLevelOne(user)
	wallet, err := harness.gateway.FindProviderWallet(context.Background(), harness.Database, user)
	if err != nil {
		t.Fatal(err)
	}

	account := harness.fake.Accounts[wallet.AccountRef]
	contact, found, err := harness.Directory.FindAccountContact(context.Background(), user)
	if err != nil || !found || account == nil || account.Email != contact.Email || wallet.AliasEmail != contact.Email {
		t.Fatalf("new account must use the verified user's own email: account=%+v wallet=%+v contact=%+v err=%v", account, wallet, contact, err)
	}
	if len(harness.fake.Accounts) != 1 || account.Country != "NG" || len(account.Persons) != 1 {
		t.Fatalf("wallet must reuse the bound Nigerian identity account: %+v", account)
	}
}

func TestBachsConnectGhanaPayoutsDoNotRequestNgnWalletOrSubmitBvn(t *testing.T) {
	harness := startFlowHarness(t)
	buyer, seller := harness.newUser("GH"), harness.newUser("GH")
	harness.markIdentityVerified(seller)
	harness.markSellerBusinessVerified(seller)
	harness.verifyToLevelOne(seller)
	accountID, _ := harness.enrollApprovedUSDPayoutDestination(buyer, seller)
	account := harness.fake.Accounts[accountID]
	if account.Country != "GH" || !account.InternationalPayouts || len(account.Persons) != 1 || account.Persons[0]["bvn"] != nil {
		t.Fatalf("Ghana must use international identity and payouts, not Nigerian BVN onboarding: %+v", account)
	}
	if _, err := harness.gateway.FindProviderWallet(context.Background(), harness.Database, seller); !errors.Is(err, paymentservices.ErrProviderWalletMissing) {
		t.Fatalf("Ghana must not get an NGN virtual-account wallet: %v", err)
	}
	for _, request := range harness.fake.RequestLog() {
		if strings.Contains(request, "/virtual-accounts") {
			t.Fatalf("international payout enrollment must not request an NGN virtual account: %s", request)
		}
	}
}
