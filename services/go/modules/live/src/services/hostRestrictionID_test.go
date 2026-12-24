package services

import (
	"testing"
)

// The restriction key must match the UUID used by the eligibility lookup.
func TestHostRestrictionUUIDCanonicalForm(t *testing.T) {
	for _, raw := range []string{
		"AABBCCDD-1122-3344-5566-778899AABBCC",
		"aabbccdd112233445566778899aabbcc",
		"{aabbccdd-1122-3344-5566-778899aabbcc}",
	} {
		id, err := canonicalHostID(raw)
		if err != nil || id != "aabbccdd-1122-3344-5566-778899aabbcc" {
			t.Fatalf("unexpected canonical UUID for %q: %v", raw, err)
		}
	}
}
