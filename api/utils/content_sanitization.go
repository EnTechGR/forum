package utils

import (
	"errors"
	"fmt"
	"html"
	"strings"

	"platform.zone01.gr/git/ychaniot/forum/config"
)

func SanitizeContent(content string) (string, error) {
	// escape HTML tags
	content = html.EscapeString(content)

	// remove extra spaces
	content = strings.TrimSpace(content)

	// nornalize new lines
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")

	// Check for empty content
	if strings.TrimSpace(content) == "" {
		return "", errors.New("content cannot be empty")
	}

	// check if content exceeds max length
	maxLen := config.Config.MaxContentLength
	if len(content) > maxLen {
		return "", fmt.Errorf("content exceeds maximum length of %d characters", maxLen)
	}

	// check if content is less than min length
	minLen := config.Config.MinContentLength
	if len(content) < minLen {
		return "", fmt.Errorf("content must be at least %d characters long", minLen)
	}

	return content, nil
}
