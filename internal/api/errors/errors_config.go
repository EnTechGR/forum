package errors

import "errors"

var (
	// method error
	ErrNotAllowed = errors.New("Method not allowed")

	// request error
	ErrInvalidRequest = errors.New("Invalid request body")

	// user errors
	ErrUserNotFound   = errors.New("user not found")
	ErrUsernameLen    = errors.New("username must be between 3 and 15 characters long")
	ErrUsernameChar   = errors.New("username can only contain alphanumeric characters and underscores")
	ErrUsernameTaken  = errors.New("username is already taken")
	ErrUsernameCreate = errors.New("Failed to create user")

	// email errors
	ErrEmailTaken  = errors.New("email is already taken")
	ErrEmailFormat = errors.New("invalid email format")

	// session errors
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")
	ErrSessionCreate   = errors.New("Failed to create session")

	// credential errors
	ErrPasswordLen        = errors.New("password must be at least 8 characters long")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrPasswordComplexity = errors.New("password must contain uppercase, lowercase, number, and special character")

	// Authentication errors
	ErrRequireAuth = errors.New("Authentication required")
	ErrAuthFailed  = errors.New("Authentication failed")

	// login errors
	ErrEmptyField = errors.New("Missing required fields")

	// Logout errors
	ErrLogoutFail = errors.New("Failed to logout")

	// category errors
	ErrCategoryNotFound = errors.New("category not found")

	// reaction errors
	ErrPostIDRequired      = errors.New("Post ID is required")
	ErrInvalidReactionType = errors.New("Invalid reaction type")
	ErrCommentIDRequired   = errors.New("Comment ID is required")
)
