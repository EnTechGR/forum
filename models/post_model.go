// models/post_model.go
package models

import (
	"time"
)

type Post struct {
	PostID     string     `json:"post_id"`
	UserID     string     `json:"user_id"`
	CategoryID string     `json:"category_id"`
	//Title      string     `json:"title"` // I notice your schema doesn't have a title, consider adding one
	Content    string     `json:"content"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  *time.Time `json:"updated_at,omitempty"`
}

type PostInput struct {
	CategoryID string `json:"category_id"`
	//Title      string `json:"title"` // Optional, depends on your UI design
	Content    string `json:"content"`
}