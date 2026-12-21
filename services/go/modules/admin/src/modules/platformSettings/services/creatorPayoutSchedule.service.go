package services

import (
	"encoding/json"
	adminerrors "nantty/modules/admin/src/errors"
	"time"
)

type CreatorPayoutSchedule struct {
	AnchorUTC       string `json:"anchorUtc"`
	MinimumNGNMinor int64  `json:"minimumNgnMinor"`
}

func validateCreatorPayoutSchedule(raw json.RawMessage) (json.RawMessage, error) {
	var schedule CreatorPayoutSchedule
	if err := decodeStrictly(raw, &schedule); err != nil {
		return nil, err
	}
	if schedule.MinimumNGNMinor <= 0 {
		return nil, adminerrors.Unprocessable("The NGN payout minimum must be positive.")
	}
	if schedule.AnchorUTC != "" {
		if _, err := time.Parse("2006-01-02", schedule.AnchorUTC); err != nil {
			return nil, adminerrors.Unprocessable("The payout anchor must be a UTC date in YYYY-MM-DD format.")
		}
	}
	return canonicalJson(schedule)
}
