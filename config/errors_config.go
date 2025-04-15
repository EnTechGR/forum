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
// Post Errors
var (
	ErrPostNotFound       = errors.New("post not found")
	ErrPostCreationFailed = errors.New("failed to create post")
	ErrPostUpdateFailed   = errors.New("failed to update post")
	ErrPostDeletionFailed = errors.New("failed to delete post")
	ErrPostNotOwned       = errors.New("post not owned by user")
)
// Comment Errors
var (
	ErrCommentNotFound       = errors.New("comment not found")
	ErrCommentCreationFailed = errors.New("failed to create comment")
	ErrCommentUpdateFailed   = errors.New("failed to update comment")
	ErrCommentDeletionFailed = errors.New("failed to delete comment")
	ErrCommentNotOwned       = errors.New("comment not owned by user")
	ErrCommentEmpty         = errors.New("comment content cannot be empty")
	ErrCommentTooLong      = errors.New("comment content exceeds maximum length")
	ErrCommentTooShort     = errors.New("comment content is too short")
	ErrCommentNotAllowed   = errors.New("commenting is not allowed on this post")
	ErrCommentNotEnabled  = errors.New("commenting is not enabled for this post")
	ErrCommentNotPermitted = errors.New("commenting is not permitted for this user")
	ErrCommentNotPermittedByUser = errors.New("commenting is not permitted by this user")
	ErrCommentNotPermittedByPost = errors.New("commenting is not permitted by this post")
)