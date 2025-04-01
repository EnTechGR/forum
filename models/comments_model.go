package models

import "time"

// Comment represents a comment on a post with its associated data
type Comment struct {
	ID        string     `json:"id"`
	Username  string     `json:"username"`
	Content   string     `json:"content"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	Likes     int        `json:"likes"`
	Dislikes  int        `json:"dislikes"`
}
