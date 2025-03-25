package config

import "errors"

var (
	// user errors
	ErrUserNotFound  = errors.New("user not found")
	ErrUsernameLen   = errors.New("username must be between 3 and 30 characters long")
	ErrUsernameChar  = errors.New("username can only contain alphanumeric characters and underscores")
	ErrUsernameTaken = errors.New("username is already taken")

	// email errors
	ErrEmailTaken  = errors.New("email is already taken")
	ErrEmailFormat = errors.New("invalid email format")

	// session errors
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")

	// credential erros
	ErrPasswordLen        = errors.New("password must be at least 8 characters long")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrPasswordComplexity = errors.New("password must contain uppercase, lowercase, number, and special character")
)
