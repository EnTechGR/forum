package repository

import (
	"database/sql"
	"fmt"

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

// GetCategoryByID retrieves a category by its ID
func (r *CategoryRepository) GetCategoryByID(id string) (*models.Category, error) {
	var category models.Category
	err := r.DB.QueryRow("SELECT category_id, category_name FROM categories WHERE category_id = ?", id).Scan(&category.ID, &category.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, config.ErrCategoryNotFound
		}
		return nil, err
	}
	return &category, nil
}

// GetCategoryID validates that a category exists and returns its ID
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

// VerifyCategoryIDs checks if all provided category IDs exist
// Returns nil if all categories exist, error otherwise
func (r *CategoryRepository) VerifyCategoryIDs(categoryIDs []string) error {
	if len(categoryIDs) == 0 {
		return fmt.Errorf("at least one category must be provided")
	}

	for _, id := range categoryIDs {
		var exists bool
		err := r.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM categories WHERE category_id = ?)", id).Scan(&exists)
		if err != nil {
			return err
		}
		if !exists {
			return config.ErrCategoryNotFound
		}
	}
	return nil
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
	rows, err := r.DB.Query("SELECT category_id, category_name FROM categories ORDER BY category_name")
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

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

// GetAllCategoriesWithPostCount retrieves all categories with post counts .. for UI representation
func (r *CategoryRepository) GetAllCategoriesWithPostCount() ([]models.CategoryResponse, error) {
	query := `
		SELECT c.category_id, c.category_name, COUNT(DISTINCT pc.post_id) as post_count
		FROM categories c
		LEFT JOIN post_categories pc ON c.category_id = pc.category_id
		GROUP BY c.category_id
		ORDER BY c.category_name
	`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.CategoryResponse
	for rows.Next() {
		var category models.CategoryResponse
		err := rows.Scan(&category.ID, &category.Name, &category.PostCount)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

// GetCategoryWithPostCount retrieves a single category with post count
func (r *CategoryRepository) GetCategoryWithPostCount(categoryID string) (*models.CategoryResponse, error) {
	query := `
		SELECT c.category_id, c.category_name, COUNT(DISTINCT pc.post_id) as post_count
		FROM categories c
		LEFT JOIN post_categories pc ON c.category_id = pc.category_id
		WHERE c.category_id = ?
		GROUP BY c.category_id
	`

	var category models.CategoryResponse
	err := r.DB.QueryRow(query, categoryID).Scan(&category.ID, &category.Name, &category.PostCount)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, config.ErrCategoryNotFound
		}
		return nil, err
	}

	return &category, nil
}
