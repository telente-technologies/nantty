package services

import (
	"testing"
	"time"

	liveservices "nantty/modules/live/src/services"
)

func TestLiveViewerWatchSecondsStaysWithinTheBroadcast(t *testing.T) {
	start := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	leftAt := start.Add(20 * time.Minute)
	if seconds := liveservices.LiveViewerWatchSeconds(start, end, start.Add(5*time.Minute), start.Add(15*time.Minute), &leftAt); seconds != 900 {
		t.Fatalf("a viewer who left counts until they left, got %d", seconds)
	}
	if seconds := liveservices.LiveViewerWatchSeconds(start, end, start.Add(-10*time.Minute), start.Add(30*time.Minute), nil); seconds != 1800 {
		t.Fatalf("time before the live started is not counted, got %d", seconds)
	}
	if seconds := liveservices.LiveViewerWatchSeconds(start, end, start.Add(50*time.Minute), end.Add(10*time.Minute), nil); seconds != 600 {
		t.Fatalf("time after the live ended is not counted, got %d", seconds)
	}
	if seconds := liveservices.LiveViewerWatchSeconds(start, end, end.Add(time.Minute), end.Add(2*time.Minute), nil); seconds != 0 {
		t.Fatalf("a viewer seen only after the end watched nothing, got %d", seconds)
	}
}

func TestLiveViewerPresenceSecondsMergesIntervalsWithinTheBroadcast(t *testing.T) {
	start := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	at := func(minutes int) *time.Time {
		moment := start.Add(time.Duration(minutes) * time.Minute)
		return &moment
	}
	intervals := []liveservices.PresenceInterval{
		{JoinedAt: start.Add(-5 * time.Minute), LeftAt: at(10)},
		{JoinedAt: *at(30), LeftAt: at(40)},
		{JoinedAt: *at(35), LeftAt: at(45)},
		{JoinedAt: *at(55), LeftAt: nil},
	}
	if seconds := liveservices.LiveViewerPresenceSeconds(start, end, intervals); seconds != (10+15+5)*60 {
		t.Fatalf("got %d", seconds)
	}
	if seconds := liveservices.LiveViewerPresenceSeconds(start, end, nil); seconds != 0 {
		t.Fatalf("no intervals means no watch time, got %d", seconds)
	}
}
