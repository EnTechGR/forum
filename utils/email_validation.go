package utils

import (
	"forum/config"
	"regexp"
)

func ValidateEmail(email string) error {
	// Email validation
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return config.ErrEmailFormat
	}

	return nil
}
