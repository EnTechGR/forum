// utils/token_test.go
package utils

import (
	"testing"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/config"
)

func init() {
	// Set up test configuration
	config.Config.SessionDuration = 24 * time.Hour
}

func TestGenerateUUID(t *testing.T) {
	// Generate multiple UUIDs to ensure they're unique
	uuids := make(map[string]bool)

	for i := 0; i < 20; i++ {

		uuid := GenerateUUID()
		// Check format
		if len(uuid) != 36 {
			t.Errorf("Generated UUID has incorrect length: %d, expected 36", len(uuid))
		}

		// Check uniqueness
		if uuids[uuid] {
			t.Errorf("Generated duplicate UUID: %s", uuid)
		}

		uuids[uuid] = true
	}
}

func TestCalculateSessionExpiry(t *testing.T) {
	// Save current time for comparison
	before := time.Now()

	// Get expiry time
	expiry := CalculateSessionExpiry()

	// Get current time after calculation
	after := time.Now()

	// Expiry should be between before+duration and after+duration
	expectedMinExpiry := before.Add(config.Config.SessionDuration)
	expectedMaxExpiry := after.Add(config.Config.SessionDuration)

	if expiry.Before(expectedMinExpiry) || expiry.After(expectedMaxExpiry) {
		t.Errorf("Session expiry time %v is outside expected range: %v to %v",
			expiry, expectedMinExpiry, expectedMaxExpiry)
	}
}
