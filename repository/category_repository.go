package repository

import (
	"database/sql"
	"forum/config"
)

type CategoryRepository struct {
	DB *sql.DB
}

// NewCategoryRepository creates a new CategoryRepository
func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{DB: db}
}

// GetCategoryID validates that a category exists and returns its ID
// Returns the category ID if it exists
// Returns a specific error if the category doesn't exist or if the database query fails
func (r *CategoryRepository) GetCategoryID(name string) (string, error) {
	var id string
	err := r.DB.QueryRow("SELECT category_id FROM categories WHERE category_name = ?", name).Scan(&id)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", config.ErrCategoryNotFound
		}
		return "", err
	}

	return id, nil
}
