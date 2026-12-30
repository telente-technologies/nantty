package services

import "time"

// CreatorPayoutPeriod uses a UTC midnight anchor. Below-minimum balances carry forward.
func CreatorPayoutPeriod(anchor string, now time.Time) (string, bool) {
	start, err := time.Parse("2006-01-02", anchor)
	if err != nil || now.Before(start) {
		return "", false
	}
	utc := now.UTC()
	day := time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
	days := int((day.Unix() - start.Unix()) / 86400)
	return start.AddDate(0, 0, (days/14)*14).Format("2006-01-02"), true
}
