package models

import (
	"time"
)

// Post represents a forum post with internal details
type Post struct {
	ID            string     `json:"id"`
	UserID        string     `json:"-"`
	Username      string     `json:"username"`
	Content       string     `json:"content"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
	CommentsCount int        `json:"comments"`
	Likes         int        `json:"likes"`
	Dislikes      int        `json:"dislikes"`
	Categories    []Category `json:"categories"`
}
	
// PostCreate contains data needed to create a new post
type PostCreate struct {
	UserID      string   `json:"user_id"`
	CategoryIDs []string `json:"category_ids" binding:"required"`
	Content     string   `json:"content" binding:"required"`
}

// PostInput represents the JSON structure for creating a new post
type PostInput struct {
	CategoryIDs []string `json:"category_ids" binding:"required"`
	Content     string   `json:"content" binding:"required"`
}

// PostUpdateInput represents the JSON structure for updating a post
type PostUpdateInput struct {
	Content     string   `json:"content" binding:"required"`
	CategoryIDs []string `json:"category_ids,omitempty"`
}
