package models

import "time"

// Comment represents a comment on a post with its associated data
type Comment struct {
	ID        string     `json:"comment_id"`
	Username  string     `json:"username"`
	Content   string     `json:"comment_content"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	Likes     int        `json:"likes"`
	Dislikes  int        `json:"dislikes"`
}

// CommentInput represents data needed to create or update a comment
type CommentInput struct {
	Content string `json:"content" binding:"required"`
}
