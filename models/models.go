package models

import (
	"time"
)

// Constants for content types and reaction types
const (
	ContentTypePost    = 1
	ContentTypeComment = 2

	ReactionTypeLike    = 1
	ReactionTypeDislike = 2
)

// User represents a forum user
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// UserAuth contains user authentication information
type UserAuth struct {
	ID           string `json:"-"` // Not exported in JSON
	UserID       string `json:"-"`
	PasswordHash string `json:"-"`
}

// Session represents a user session
type Session struct {
	ID        string    `json:"-"`
	UserID    string    `json:"-"`
	CreatedAt time.Time `json:"-"`
	ExpiresAt time.Time `json:"-"`
}

// Category represents a post category
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Post represents a forum post
type Post struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id,omitempty"`
	Content   string    `json:"content"`
	IsDeleted bool      `json:"is_deleted,omitempty"`
	IsEdited  bool      `json:"is_edited,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Additional fields not in the database
	User       *User      `json:"user,omitempty"`
	Categories []Category `json:"categories,omitempty"`
	Comments   []Comment  `json:"comments,omitempty"`
	Reactions  []Reaction `json:"reactions,omitempty"`
}

// Comment represents a comment on a post
type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	UserID    string    `json:"user_id,omitempty"`
	Content   string    `json:"content"`
	IsDeleted bool      `json:"is_deleted,omitempty"`
	IsEdited  bool      `json:"is_edited,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Additional fields not in the database
	User      *User      `json:"user,omitempty"`
	Reactions []Reaction `json:"reactions,omitempty"`
}

// Reaction represents a user reaction to content
type Reaction struct {
	ID          string    `json:"id"`
	ContentType int       `json:"content_type"` // 1 for post, 2 for comment
	ContentID   string    `json:"content_id"`
	UserID      string    `json:"user_id,omitempty"`
	TypeID      int       `json:"type_id"`
	CreatedAt   time.Time `json:"created_at"`

	// Additional fields not in the database
	User *User `json:"user,omitempty"`
}
