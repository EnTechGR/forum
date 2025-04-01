package models

import "time"

// Standard api response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// LoginResponse is the data response after successful login
type LoginResponse struct {
	User      User   `json:"user"`
	SessionID string `json:"session_id"`
}

// PostResponse is what users should see when they get a post
type PostResponse struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	CategoryName string     `json:"category"`
	Content      string     `json:"content"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
	Likes        int        `json:"likes"`
	Dislikes     int        `json:"dislikes"`
	Comments     int        `json:"comments"`
}

// SinglePostResponse represents a complete post view with all comments
type SinglePostResponse struct {
	ID           string     `json:"id"`
	Username     string     `json:"username"`
	CategoryName string     `json:"category"`
	Content      string     `json:"content"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
	Likes        int        `json:"likes"`
	Dislikes     int        `json:"dislikes"`
	CommentCount int        `json:"comment_count"`
	Comments     []Comment  `json:"comments"`
}
