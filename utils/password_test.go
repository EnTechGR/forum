// utils/password_test.go
package utils

import (
	"testing"
)

func TestPasswordHashAndVerify(t *testing.T) {
	// Test cases
	passwords := []string{
		"Password123!",
		"AnotherStr0ngP@ssword",
		"Complex_P@ssw0rd-With-Symbols",
	}

	for _, password := range passwords {

		t.Logf("Testing password: %s", password)

		// Test hashing
		hash, err := HashPassword(password)
		if err != nil {
			t.Errorf("Failed to hash password '%s': %v", password, err)
		}

		// Verify hash length (bcrypt hashes are fixed length)
		if len(hash) != 60 {
			t.Errorf("Hash length is %d, expected 60", len(hash))
		}

		// Test verification with correct password
		if !CheckPasswordHash(password, hash) {
			t.Errorf("Password verification failed for correct password: %s", password)
		}

		// Test verification with incorrect password
		if CheckPasswordHash(password+"wrong", hash) {
			t.Errorf("Password verification succeeded for incorrect password")
		}

		t.Logf("Password hashing and verification succeeded for: %s", password)

	}
}
