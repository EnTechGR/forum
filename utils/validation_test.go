// utils/validation_test.go
package utils

import (
	"forum/config"
	"testing"
)

func init() {
	// Initialize config with test values
	config.Config.Auth.MaxUsernameLen = 15
	config.Config.Auth.MinUsernameLen = 3
	config.Config.Auth.MinPasswordLen = 8
	config.Config.Auth.MaxPasswordLen = 19
}

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name        string
		username    string
		expectError bool
	}{
		{
			name:        "Valid username",
			username:    "validuser",
			expectError: false,
		},
		{
			name:        "Valid username with underscore",
			username:    "valid_user_123",
			expectError: false,
		},
		{
			name:        "Too short username",
			username:    "ab",
			expectError: true,
		},
		{
			name:        "Too long username",
			username:    "usernametoooooolong",
			expectError: true,
		},
		{
			name:        "Username with special chars",
			username:    "user@name",
			expectError: true,
		},
		{
			name:        "Username with spaces",
			username:    "user name",
			expectError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Logf("Testing username: %s", test.username)

			err := ValidateUsername(test.username)

			if test.expectError && err == nil {
				t.Errorf("Expected error but got none for username: %s", test.username)
			}
			if !test.expectError && err != nil {
				t.Errorf("Expected no error but got: %v for username: %s", err, test.username)
			}

			if err != nil {
				t.Logf("Validation error: %v", err)
			} else {
				t.Logf("Validation success")
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		expectError bool
	}{
		{
			name:        "Valid email",
			email:       "test@example.com",
			expectError: false,
		},
		{
			name:        "Valid email with subdomain",
			email:       "test@sub.example.com",
			expectError: false,
		},
		{
			name:        "Email with no @",
			email:       "testexample.com",
			expectError: true,
		},
		{
			name:        "Email with no domain",
			email:       "test@",
			expectError: true,
		},
		{
			name:        "Email with no username",
			email:       "@example.com",
			expectError: true,
		},
		{
			name:        "Email with invalid chars",
			email:       "test!@example.com",
			expectError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			t.Logf("Testing email: %s", test.email)

			err := ValidateEmail(test.email)

			if test.expectError && err == nil {
				t.Errorf("Expected error but got none for email: %s", test.email)
			}
			if !test.expectError && err != nil {
				t.Errorf("Expected no error but got: %v for email: %s", err, test.email)
			}

			if err != nil {
				t.Logf("Validation error: %v", err)
			} else {
				t.Logf("Validation success")
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name        string
		password    string
		expectError bool
	}{
		{
			name:        "Valid password",
			password:    "Password123!",
			expectError: false,
		},
		{
			name:        "Too short password",
			password:    "Pass1!",
			expectError: true,
		},
		{
			name:        "No uppercase",
			password:    "password123!",
			expectError: true,
		},
		{
			name:        "No lowercase",
			password:    "PASSWORD123!",
			expectError: true,
		},
		{
			name:        "No number",
			password:    "Password!!!",
			expectError: true,
		},
		{
			name:        "No special character",
			password:    "Password123",
			expectError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Logf("Testing password: %s", test.password)

			err := ValidatePassword(test.password)

			if test.expectError && err == nil {
				t.Errorf("Expected error but got none for password: %s", test.password)
			}
			if !test.expectError && err != nil {
				t.Errorf("Expected no error but got: %v for password: %s", err, test.password)
			}

			if err != nil {
				t.Logf("Validation error: %v", err)
			} else {
				t.Logf("Validation success")
			}
		})
	}
}
