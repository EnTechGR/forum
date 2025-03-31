package repository

import (
	"database/sql"
	"errors"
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

// Create creates a new post
func (r *PostRepository) Create(userID, categoryID, content string) (*models.Post, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, err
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
		return nil, errors.New("failed to insert post: " + err.Error())
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	// Return the post
	post := &models.Post{
		ID:         postID,
		UserID:     userID,
		CategoryID: categoryID,
		Content:    content,
		CreatedAt:  now,
	}
	return post, nil
}

// GetAllPosts retrieves all posts from the database
// GetAllPosts retrieves all posts with user and category information
func (r *PostRepository) GetAllPosts() ([]models.PostResponse, error) {
	query := `
        SELECT p.post_id, u.username, c.category_name, p.content, p.created_at, p.updated_at 
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        JOIN categories c ON p.category_id = c.category_id
        ORDER BY p.created_at DESC
    `
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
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
		)
		if err != nil {
			return nil, err
		}

		// Only set UpdatedAt if it's not NULL
		if updatedAt.Valid {
			post.UpdatedAt = &updatedAt.Time
		} else {
			post.UpdatedAt = nil // Explicitly set to nil for NULL values
		}

		posts = append(posts, post)
	}

	return posts, nil
}

// GetPostByID retrieves a post by its ID
func (r *PostRepository) GetPostByID(postID string) (*models.PostResponse, error) {
	query := `
    	SELECT p.post_id, u.username, c.category_name, p.content, p.created_at, p.updated_at 
    	FROM posts p
    	JOIN users u ON p.user_id = u.user_id
    	JOIN categories c ON p.category_id = c.category_id
    	WHERE c.category_id = ?
    	ORDER BY p.created_at DESC
	`
	row := r.DB.QueryRow(query, postID)

	var post models.PostResponse
	var updatedAt sql.NullTime // Use sql.NullTime for nullable time columns

	err := row.Scan(
		&post.ID,
		&post.Username,
		&post.CategoryName,
		&post.Content,
		&post.CreatedAt,
		&updatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("post not found")
		}
		return nil, err
	}

	if updatedAt.Valid {
		post.UpdatedAt = &updatedAt.Time
	} else {
		post.UpdatedAt = nil // Explicitly set to nil for NULL values
	}

	return &post, nil
}

// GetPostsByCategory retrieves posts by category ID
func (r *PostRepository) GetPostsByCategory(categoryID string) ([]models.PostResponse, error) {
	query := `
		SELECT p.post_id, u.username, c.category_name, p.content, p.created_at, p.updated_at 
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		WHERE p.category_id = ?
	`
	rows, err := r.DB.Query(query, categoryID)
	if err != nil {
		return nil, err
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
		)
		if err != nil {
			return nil, err
		}

		if updatedAt.Valid {
			post.UpdatedAt = &updatedAt.Time
		} else {
			post.UpdatedAt = nil // Explicitly set to nil for NULL values
		}

		posts = append(posts, post)
	}

	return posts, nil
}
