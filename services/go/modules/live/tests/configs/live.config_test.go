package configs_test

import (
	"strings"
	"testing"

	"nantty/modules/live/src/configs"
	platformconfig "nantty/platform/config"
)

func TestReadLiveSettingsRejectsParticipantTokenTTLAboveIssuerLimit(t *testing.T) {
	t.Setenv("LIVE_DATABASE_URL", "postgres://user:pass@localhost:5432/live")
	t.Setenv("LIVEKIT_API_SECRET", "test-secret")
	t.Setenv("LIVE_MEDIA_TOKEN_TTL", "15m")

	reader := platformconfig.NewEnvironmentReader()
	configs.ReadLiveSettingsFromEnvironment(reader)
	err := reader.CombinedConfigurationError()
	if err == nil || !strings.Contains(err.Error(), "LIVE_MEDIA_TOKEN_TTL must be no longer than 10m") {
		t.Fatalf("configuration error = %v, want TTL maximum validation", err)
	}
}
