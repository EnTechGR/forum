package models

// Category represents a forum category
type Category struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	Name   string `json:"name"`
}
