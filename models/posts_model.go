package models

import (
	"time"
)

// Post represents a forum post with full details
type Post struct {
	ID           string     `json:"id"`
	UserID       string     `json:"-"`
	Username     string     `json:"username"`
	CategoryID   string     `json:"category_id"`
	CategoryName string     `json:"category_name"`
	Content      string     `json:"content"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
	Comments     int        `json:"comments"`
	Likes        int        `json:"likes"`
	Dislikes     int        `json:"dislikes"`
}

// PostCreate contains data needed to create a new post
type PostCreate struct {
	UserID     string `json:"user_id"`
	CategoryID string `json:"category_id" binding:"required"`
	Content    string `json:"content" binding:"required"`
}

// PostInput represents the JSON structure for creating a new post
type PostInput struct {
	CategoryID string `json:"category_id"`
	Content    string `json:"content"`
}

// PostUpdate contains data needed to update an existing post
type PostUpdate struct {
	ID         string `json:"id"`
	CategoryID string `json:"category_id" binding:"required"`
	Content    string `json:"content" binding:"required"`
}

