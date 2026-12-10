package updatelivecoinsupport_test

import (
	"encoding/json"
	"testing"

	"nantty/modules/live/src/modules/sessions/commands/updateLiveCoinSupport"
)

func TestCoinSupportResponseMatchesLiveSessionContract(t *testing.T) {
	encoded, err := json.Marshal(updatelivecoinsupport.Result{LiveId: "live-1", CoinDonationsEnabled: true})
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["liveId"] != "live-1" || payload["coinDonationsEnabled"] != true {
		t.Fatalf("response = %s, want liveId and coinDonationsEnabled", encoded)
	}
	for _, retiredField := range []string{"giftsEnabled", "enabled"} {
		if _, exists := payload[retiredField]; exists {
			t.Fatalf("response contains retired/mismatched key %q: %s", retiredField, encoded)
		}
	}
}
