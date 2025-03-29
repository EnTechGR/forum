package repository

import "database/sql"

type CategoryRepository struct {
	DB *sql.DB
}

// NewCategoryRepository creates a new CategoryRepository
func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{DB: db}
}

// GetIDByName retrieves a category ID by its name
func (r *CategoryRepository) GetIDByName(name string) (string, error) {
	var id string
	err := r.DB.QueryRow("SELECT category_id FROM categories WHERE category_name = ?", name).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}
