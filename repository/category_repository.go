// repository/category_repository.go
package repository

import (
	"database/sql"
)

type Category struct {
	CategoryID string `json:"category_id"`
	Name       string `json:"name"`
}

type CategoryRepository struct {
	DB *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{DB: db}
}

func (r *CategoryRepository) GetAllCategories() ([]Category, error) {
	rows, err := r.DB.Query("SELECT category_id, category_name FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var category Category
		err := rows.Scan(&category.CategoryID, &category.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}

func (r *CategoryRepository) GetCategoryByID(categoryID string) (Category, error) {
	var category Category
	err := r.DB.QueryRow("SELECT category_id, category_name FROM categories WHERE category_id = ?", categoryID).Scan(&category.CategoryID, &category.Name)
	if err != nil {
		return Category{}, err
	}
	return category, nil
}