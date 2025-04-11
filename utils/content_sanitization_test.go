// utils/content_sanitization_test.go
package utils

import (
	"forum/config"
	"strings"
	"testing"
)

func init() {
	// Initialize config with test values
	config.Config.Content.MaxContentLength = 500
	config.Config.Content.MinContentLength = 5
}

func TestSanitizeContent(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    string
		expectError bool
	}{
		{
			name:        "Valid content",
			input:       "This is valid content.",
			expected:    "This is valid content.",
			expectError: false,
		},
		{
			name:        "Content with HTML",
			input:       "Content with <script>alert('XSS')</script> tags",
			expected:    "Content with &lt;script&gt;alert(&#39;XSS&#39;)&lt;/script&gt; tags",
			expectError: false,
		},
		{
			name:        "Content with mixed newlines",
			input:       "Line 1\r\nLine 2\rLine 3",
			expected:    "Line 1\nLine 2\nLine 3",
			expectError: false,
		},
		{
			name:        "Too short content",
			input:       "Hi",
			expected:    "",
			expectError: true,
		},
		{
			name:        "Empty content",
			input:       "",
			expected:    "",
			expectError: true,
		},
		{
			name:        "Too long content",
			input:       strings.Repeat("a", config.Config.Content.MaxContentLength+1),
			expected:    "",
			expectError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			t.Logf("Testing content: %s", test.input)
			// Call the function to test
			result, err := SanitizeContent(test.input)

			// Check error expectations
			if test.expectError && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !test.expectError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}

			// If we expect success, check the result
			if !test.expectError && result != test.expected {
				t.Errorf("Expected '%s' but got '%s'", test.expected, result)
			}

			t.Logf("Sanitization result: %s", result)
			if err != nil {
				t.Logf("Sanitization error: %v", err)
			} else {
				t.Logf("Sanitization success")
			}
		})
	}
}
