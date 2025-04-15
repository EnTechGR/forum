package models

// Category represents a forum category
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CategoryResponse represents a category with its posts count
type CategoryResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	PostCount int    `json:"post_count"`
}
