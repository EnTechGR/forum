// repository/category_repository.go
package repository

import (
	"database/sql"
	"fmt"

	"forum/models"
)

// CategoryRepository handles category-related database operations
type CategoryRepository struct {
	DB *sql.DB
}

// NewCategoryRepository creates a new CategoryRepository
func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{DB: db}
}

// GetAll retrieves all categories
func (r *CategoryRepository) GetAll() ([]*models.Category, error) {
	query := `
        SELECT category_id, category_number, category_name
        FROM categories
        ORDER BY category_number ASC
    `

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %v", err)
	}
	defer rows.Close()

	var categories []*models.Category
	for rows.Next() {
		category := &models.Category{}
		err := rows.Scan(&category.ID, &category.Number, &category.Name)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category row: %v", err)
		}
		categories = append(categories, category)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating category rows: %v", err)
	}

	return categories, nil
}

// GetByID retrieves a category by its ID
func (r *CategoryRepository) GetByID(categoryID string) (*models.Category, error) {
	query := `
        SELECT category_id, category_number, category_name
        FROM categories
        WHERE category_id = ?
    `

	category := &models.Category{}
	err := r.DB.QueryRow(query, categoryID).Scan(&category.ID, &category.Number, &category.Name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("category not found")
		}
		return nil, fmt.Errorf("failed to get category: %v", err)
	}

	return category, nil
}

// GetPostsByCategory retrieves all posts for a specific category
func (r *CategoryRepository) GetPostsByCategory(categoryID string) ([]*models.Post, error) {
	query := `
		SELECT p.post_id, p.user_id, u.username, p.category_id, c.category_name, 
			   p.content, p.created_at, p.updated_at,
			   (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
			   (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
			   (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		WHERE p.category_id = ?
		ORDER BY p.created_at DESC
	`

	rows, err := r.DB.Query(query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts by category: %v", err)
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		post := &models.Post{}
		var updatedAt sql.NullTime

		err := rows.Scan(
			&post.ID, &post.UserID, &post.Username, &post.CategoryID, &post.CategoryName,
			&post.Content, &post.CreatedAt, &updatedAt,
			&post.Comments, &post.Likes, &post.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post row: %v", err)
		}

		if updatedAt.Valid {
			t := updatedAt.Time
			post.UpdatedAt = &t
		}

		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating post rows: %v", err)
	}

	return posts, nil
}
