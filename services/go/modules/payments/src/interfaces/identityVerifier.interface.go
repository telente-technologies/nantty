package interfaces

import (
	"context"
	"time"
)

type PayoutIdentityRequest struct {
	UserId         string
	Email          string
	FirstName      string
	LastName       string
	Country        string
	Bvn            string
	BankCode       string
	AccountNumber  string
	SubjectId      string
	IdempotencyKey string
	RetryExisting  bool
}

type IdentityVerifier interface {
	ResolveBankAccountName(ctx context.Context, bankCode, accountNumber string) (string, error)
	ListBanks(ctx context.Context, countryCode string) ([]Bank, error)
	RequestPayoutIdentityCheck(ctx context.Context, request PayoutIdentityRequest) (string, error)
}

type CountryIdentityVerifier interface {
	ResolveBankAccountNameInCountry(ctx context.Context, countryCode, bankCode, accountNumber string) (string, error)
}

type AccountVerificationStatus string

const (
	AccountVerificationPending  AccountVerificationStatus = "pending"
	AccountVerificationVerified AccountVerificationStatus = "verified"
	AccountVerificationRejected AccountVerificationStatus = "rejected"
)

type AccountVerification struct {
	AccountId      string
	Status         AccountVerificationStatus
	PayoutsEnabled bool
	Requirements   []string
	Reason         string
}

type OnboardingLink struct {
	Url       string
	ExpiresAt *time.Time
}

type AccountVerificationProvider interface {
	CreateOnboardingLink(ctx context.Context, accountId, returnUrl, refreshUrl string) (OnboardingLink, error)
	ReadAccountVerification(ctx context.Context, accountId string) (AccountVerification, error)
}

type ComplianceFile struct {
	AccountId   string
	Purpose     string
	FileName    string
	ContentType string
	Content     []byte
}

type BusinessStructure struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ComplianceDocumentProvider interface {
	UploadComplianceFile(ctx context.Context, file ComplianceFile) (string, error)
	AttachPersonDocument(ctx context.Context, accountId, personId, fileId string) error
	AttachCompanyDocument(ctx context.Context, accountId, document, fileId string) error
	ListBusinessStructures(ctx context.Context, countryCode string) ([]BusinessStructure, error)
}
