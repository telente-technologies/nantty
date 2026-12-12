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
