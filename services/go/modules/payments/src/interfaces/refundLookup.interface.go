package interfaces

import (
	"context"
	"errors"
	"strings"
	"time"
)

var ErrRefundNotSubmitted = errors.New("the refund was not submitted to the provider")

func RefundNotSubmitted(err error) error {
	if err == nil {
		return nil
	}
	return errors.Join(ErrRefundNotSubmitted, err)
}

type RefundLookup struct {
	ProviderChargeId   string
	ProviderCheckoutId string
	ChargeReference    string
	RefundReference    string
	SubmittedAfter     time.Time
}

type RefundLookupProvider interface {
	FindRefundByReference(ctx context.Context, lookup RefundLookup) (RefundResult, bool, error)
}

func RefundReferenceNote(reason, refundReference string) string {
	if refundReference == "" {
		return reason
	}
	marker := " [ref:" + refundReference + "]"
	if len(reason)+len(marker) > 250 {
		reason = reason[:max(0, 250-len(marker))]
	}
	return reason + marker
}

func NoteCarriesRefundReference(note, refundReference string) bool {
	return refundReference != "" && strings.Contains(note, "[ref:"+refundReference+"]")
}
