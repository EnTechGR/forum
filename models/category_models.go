package models

// Category represents a forum category
type Category struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	Name   string `json:"name"`
}

// CategoryWithPostCount represents a category with post count information
type CategoryWithPostCount struct {
	ID        string `json:"id"`
	Number    int    `json:"number"`
	Name      string `json:"name"`
	PostCount int    `json:"post_count"`
}