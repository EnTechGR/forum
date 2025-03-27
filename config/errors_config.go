package config

import "errors"

// Authentication errors
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailTaken         = errors.New("email is already taken")
	ErrUsernameTaken      = errors.New("username is already taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionExpired     = errors.New("session expired")
)

// Validation errors
var (
	ErrInvalidUsername = errors.New("username must be between 3 and 15 characters and contain only alphanumeric characters and underscores")
	ErrInvalidEmail    = errors.New("invalid email format")
	ErrInvalidPassword = errors.New("password must be between 1 and 19 characters") // You should strengthen this requirement
)

// Post errors
var (
	ErrPostNotFound   = errors.New("post not found")
	ErrPostCreation   = errors.New("failed to create post")
	ErrInvalidContent = errors.New("invalid post content")
)

// Comment errors
var (
	ErrCommentNotFound = errors.New("comment not found")
	ErrCommentCreation = errors.New("failed to create comment")
)

// Reaction errors
var (
	ErrReactionExists   = errors.New("reaction already exists")
	ErrReactionNotFound = errors.New("reaction not found")
	ErrInvalidReaction  = errors.New("invalid reaction type")
)

// Category errors
var (
	ErrCategoryNotFound = errors.New("category not found")
)

// Database errors
var (
	ErrDatabaseConnection = errors.New("database connection error")
	ErrTransactionFailed  = errors.New("database transaction failed")
)

// Authorization errors
var (
	ErrUnauthorized       = errors.New("unauthorized access")
	ErrInsufficientRights = errors.New("insufficient rights to perform this action")
)

// Request errors
var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrRateLimited    = errors.New("too many requests")
)
