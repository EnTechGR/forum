package utils

import (
	"regexp"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
)

func ValidateEmail(email string) error {
	// Email validation
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return errors.ErrEmailFormat
	}

	return nil
}
