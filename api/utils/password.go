package utils

import (
	"platform.zone01.gr/git/ychaniot/forum/config"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword creates a bcrypt hash of the password using configuerd cost
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), config.Config.BCryptCost)
	return string(bytes), err
}

// CheckPasswordHash compares a bcrypt hashed password with a plain password
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
