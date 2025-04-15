// repository/category_repository.go
package repository

import (
	"database/sql"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/models"
)

// CategoryRepository handles category-related database operations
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

// GetCategoryName retrieves the category name by its ID
func (r *CategoryRepository) GetCategoryName(id string) (string, error) {
	var name string
	err := r.DB.QueryRow("SELECT category_name FROM categories WHERE category_id = ?", id).Scan(&name)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", config.ErrCategoryNotFound
		}
		return "", err
	}
	return name, nil
}

// GetAllCategories retrieves all categories from the database
func (r *CategoryRepository) GetAllCategories() ([]models.Category, error) {
	rows, err := r.DB.Query("SELECT category_id, category_name FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(&category.ID, &category.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}
