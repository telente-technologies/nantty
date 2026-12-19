package integrations

import (
	"context"
	"nantty/modules/payments/src/interfaces"
	"strings"
	"time"
)

func bachsTransferReference(transfer bachsTransferBody) string {
	if transfer.TransferGroup != nil && *transfer.TransferGroup != "" {
		return *transfer.TransferGroup
	}
	return firstNonEmptyString(transfer.Metadata["reference"], transfer.ID)
}

func (provider *BachsProvider) verifyTransferGroup(ctx context.Context, reference string) (interfaces.TransferResult, bool, error) {
	transfers, err := provider.listTransfers(ctx, "", provider.clock().Add(-30*24*time.Hour))
	if err != nil {
		return interfaces.TransferResult{}, false, err
	}
	var final *bachsTransferBody
	for index := range transfers {
		if bachsTransferReference(transfers[index]) == reference && transfers[index].Metadata["final"] == "true" {
			final = &transfers[index]
		}
	}
	if final == nil {
		return interfaces.TransferResult{}, false, nil
	}
	result := interfaces.TransferResult{ProviderTransferId: final.ID, Outcome: interfaces.OutcomePending}
	if strings.EqualFold(final.Status, "paid") {
		result.Outcome = interfaces.OutcomeSucceeded
	}
	return result, true, nil
}
