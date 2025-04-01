package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/models"
	"forum/utils"
	"time"
)

type PostRepository struct {
	DB *sql.DB
}

// NewPostRepository creates a new PostRepository
func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{DB: db}
}

// Create creates a new post and returns a PostResponse
func (r *PostRepository) Create(userID, username, categoryID, content string) (*models.PostResponse, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Create a new post ID
	postID := utils.GenerateUUID()

	// Get the current time
	now := time.Now()

	// Insert the new post
	_, err = tx.Exec(
		"INSERT INTO posts (post_id, user_id, category_id, content, created_at) VALUES (?, ?, ?, ?, ?)",
		postID, userID, categoryID, content, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert post: %v", err)
	}

	// Get the category name
	var categoryName string
	err = tx.QueryRow("SELECT category_name FROM categories WHERE category_id = ?", categoryID).Scan(&categoryName)
	if err != nil {
		return nil, fmt.Errorf("failed to get category name: %v", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Return the post response
	postResponse := &models.PostResponse{
		ID:           postID,
		Username:     username,
		CategoryName: categoryName,
		Content:      content,
		CreatedAt:    now,
		UpdatedAt:    nil,
		Likes:        0,
		Dislikes:     0,
		Comments:     0,
	}

	return postResponse, nil
}

// GetAllPosts retrieves all posts with user and category information including engagement metrics
func (r *PostRepository) GetAllPosts() ([]models.PostResponse, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Query with subqueries for counts
	query := `
        SELECT 
            p.post_id, 
            u.username, 
            c.category_name, 
            p.content, 
            p.created_at, 
            p.updated_at,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes,
            (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comments
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        JOIN categories c ON p.category_id = c.category_id
        ORDER BY p.created_at DESC
    `

	rows, err := tx.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts: %v", err)
	}
	defer rows.Close()

	var posts []models.PostResponse
	for rows.Next() {
		var post models.PostResponse
		var updatedAt sql.NullTime // Use sql.NullTime for nullable time columns

		err := rows.Scan(
			&post.ID,
			&post.Username,
			&post.CategoryName,
			&post.Content,
			&post.CreatedAt,
			&updatedAt,
			&post.Likes,
			&post.Dislikes,
			&post.Comments,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post row: %v", err)
		}

		// Only set UpdatedAt if it's not NULL
		if updatedAt.Valid {
			post.UpdatedAt = &updatedAt.Time
		} else {
			post.UpdatedAt = nil // Explicitly set to nil for NULL values
		}

		posts = append(posts, post)
	}

	// Check for errors from iterating over rows
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return posts, nil
}

// GetPostByID retrieves a post by its ID with likes, dislikes, and comment counts
func (r *PostRepository) GetPostByID(postID string) (*models.PostResponse, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Single query with subqueries for counts
	query := `
		SELECT 
			p.post_id, 
			u.username, 
			c.category_name, 
			p.content, 
			p.created_at, 
			p.updated_at,
			(SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
			(SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes,
			(SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comments
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		WHERE p.post_id = ?
	`

	var post models.PostResponse
	var updatedAt sql.NullTime

	err = tx.QueryRow(query, postID).Scan(
		&post.ID,
		&post.Username,
		&post.CategoryName,
		&post.Content,
		&post.CreatedAt,
		&updatedAt,
		&post.Likes,
		&post.Dislikes,
		&post.Comments,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("post not found")
		}
		return nil, fmt.Errorf("failed to retrieve post: %v", err)
	}

	if updatedAt.Valid {
		post.UpdatedAt = &updatedAt.Time
	} else {
		post.UpdatedAt = nil
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return &post, nil
}

// GetPostsByCategory retrieves posts by category ID with engagement metrics
func (r *PostRepository) GetPostsByCategory(categoryID string) ([]models.PostResponse, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Query with subqueries for counts
	query := `
        SELECT 
            p.post_id, 
            u.username, 
            c.category_name, 
            p.content, 
            p.created_at, 
            p.updated_at,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes,
            (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comments
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        JOIN categories c ON p.category_id = c.category_id
        WHERE p.category_id = ?
        ORDER BY p.created_at DESC
    `

	rows, err := tx.Query(query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts by category: %v", err)
	}
	defer rows.Close()

	var posts []models.PostResponse
	for rows.Next() {
		var post models.PostResponse
		var updatedAt sql.NullTime // Use sql.NullTime for nullable time columns

		err := rows.Scan(
			&post.ID,
			&post.Username,
			&post.CategoryName,
			&post.Content,
			&post.CreatedAt,
			&updatedAt,
			&post.Likes,
			&post.Dislikes,
			&post.Comments,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post row: %v", err)
		}

		if updatedAt.Valid {
			post.UpdatedAt = &updatedAt.Time
		} else {
			post.UpdatedAt = nil // Explicitly set to nil for NULL values
		}

		posts = append(posts, post)
	}

	// Check for errors from iterating over rows
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return posts, nil
}
