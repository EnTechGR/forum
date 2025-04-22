package models

import "time"

// APIResponse is the standard response structure for all API endpoints
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	CSRFToken string      `json:"csrf_token,omitempty"` // Optional CSRF token for responses that need to refresh it
}

// LoginResponse is the data response after successful login
type LoginResponse struct {
	User      User   `json:"user"`
	SessionID string `json:"session_id"`
	CSRFToken string `json:"csrf_token"` // Added CSRF token field
}

// RegisterResponse is the data response after successful registration
type RegisterResponse struct {
	User      User   `json:"user"`
	CSRFToken string `json:"csrf_token"`
}

// PostResponse is what users should see when they get a post
type PostResponse struct {
	ID         string     `json:"post_id"`
	Username   string     `json:"username"`
	Categories []Category `json:"categories"`
	Content    string     `json:"post_content"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at,omitempty"`
	Likes      int        `json:"likes"`
	Dislikes   int        `json:"dislikes"`
	Comments   int        `json:"comments"`
}

// SinglePostResponse represents a complete post view with all comments
type SinglePostResponse struct {
	ID         string     `json:"post_id"`
	Username   string     `json:"username"`
	Categories []Category `json:"categories"`
	Content    string     `json:"post_content"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at,omitempty"`
	Likes      int        `json:"likes"`
	Dislikes   int        `json:"dislikes"`
	Comments   []Comment  `json:"comments"`
}
