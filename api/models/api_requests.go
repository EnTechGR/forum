package models

// UserRegistration is used for registration requests
type UserRegistration struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

// UserLogin is used for login requests
type UserLogin struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// CreatePostRequest is used for creating new posts
type CreatePostRequest struct {
	CategoryNames []string `json:"category_names" binding:"required"` // Change from single to array
	Content       string   `json:"content" binding:"required"`
}

// CreateCommentRequest is used for creating new comments
type CreateCommentRequest struct {
	Content string `json:"content" binding:"required"`
}
