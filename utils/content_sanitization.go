package utils

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"
)

const (
	MAX_CONTENT_LEN = 500
	MIN_CONTENT_LEN = 5
)

func SanitizeContent(content string) (string, error) {
	// escape HTML tags
	content = html.EscapeString(content)

	// remove extra spaces
	content = strings.TrimSpace(content)

	// nornalize new lines
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")

	// remove non-printable characters
	re := regexp.MustCompile(`[\x00-\x1F\x7F]`)
	content = re.ReplaceAllString(content, "")

	// Check for empty content
	if strings.TrimSpace(content) == "" {
		return "", errors.New("post content cannot be empty")
	}

	// check if content exceeds max length
	if len(content) > MAX_CONTENT_LEN {
		return "", fmt.Errorf("content exceeds maximum length of %d characters", MAX_CONTENT_LEN)
	}
	// check if content is less than min length
	if len(content) < MIN_CONTENT_LEN {
		return "", fmt.Errorf("content must be at least %d characters long", MIN_CONTENT_LEN)
	}

	return content, nil
}
