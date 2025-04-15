package config

import "errors"

// Authentication Errors
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailTaken         = errors.New("email is already taken")
	ErrUsernameTaken      = errors.New("username is already taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrRequireAuth        = errors.New("authentication required")
	ErrAuthFailed         = errors.New("authentication failed")
	ErrUsernameCreate     = errors.New("failed to create user")
)

// Session Errors
var (
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")
	ErrSessionCreation = errors.New("failed to create session")
	ErrLogoutFailed    = errors.New("failed to logout")
)

// Request Errors
var (
	ErrInvalidRequestBody = errors.New("invalid request body")
	ErrNotAllowed         = errors.New("method not allowed")
	ErrBadRequest         = errors.New("bad request")
)

// Validation Errors
var (
	ErrInvalidEmail        = errors.New("invalid email format")
	ErrInvalidUsername     = errors.New("username can only contain alphanumeric characters and underscores")
	ErrUsernameLengthLimit = errors.New("username must be between 3 and 15 characters long")
	ErrRequiredCredentials = errors.New("email and password are required")
	ErrEmptyField          = errors.New("missing required fields")
	ErrInvalidPassword     = errors.New("password must contain uppercase, lowercase, number, and special character")
	ErrPasswordLengthMin   = errors.New("password must be at least 8 characters long")
	ErrPasswordLengthLimit = errors.New("password must be between 1 and 19 characters")
)

// Server Errors
var (
	ErrInternal      = errors.New("internal server error")
	ErrDatabaseError = errors.New("database error")
)

// Authorization Errors
var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

// Content Errors
var (
	ErrContentEmpty    = errors.New("content cannot be empty")
	ErrContentTooLong  = errors.New("content exceeds maximum length")
	ErrContentTooShort = errors.New("content is too short")
)

// Category Errors
var (
	ErrCategoryNotFound = errors.New("category not found")
)

// Reaction Errors
var (
	ErrPostIDRequired      = errors.New("post ID is required")
	ErrInvalidReactionType = errors.New("invalid reaction type")
	ErrCommentIDRequired   = errors.New("comment ID is required")
)
