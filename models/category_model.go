package models

type Category struct {
	ID     string `json:"id"`
	Number int    `json:"category_number"`
	Name   string `json:"name"`
}
