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
