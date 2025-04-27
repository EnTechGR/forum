package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/utils"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

type CommentRepository struct {
	DB *sql.DB
}

// NewCommentRepository creates a new CommentRepository
func NewCommentRepository(db *sql.DB) *CommentRepository {
	return &CommentRepository{DB: db}
}

// Create creates a new comment
func (r *CommentRepository) Create(userID, username, postID, content string) (*models.Comment, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Verify the post exists
	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM posts WHERE post_id = ?)", postID).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to verify post existence: %v", err)
	}
	if !exists {
		return nil, errors.New("post not found")
	}

	// Create a new comment ID
	commentID := utils.GenerateUUID()

	// Get the current time
	now := time.Now()

	// Insert the new comment
	_, err = tx.Exec(
		"INSERT INTO comments (comment_id, post_id, user_id, content, created_at) VALUES (?, ?, ?, ?, ?)",
		commentID, postID, userID, content, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert comment: %v", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Return the comment
	comment := &models.Comment{
		ID:        commentID,
		Username:  username,
		Content:   content,
		CreatedAt: now,
		UpdatedAt: nil,
		Likes:     0,
		Dislikes:  0,
	}

	return comment, nil
}

// GetCommentsByPostID retrieves all comments for a post with reaction counts
func (r *CommentRepository) GetCommentsByPostID(postID string) ([]models.Comment, error) {
	query := `
        SELECT 
            c.comment_id, 
            u.username, 
            c.content, 
            c.created_at, 
            c.updated_at,
            (SELECT COUNT(*) FROM reactions WHERE comment_id = c.comment_id AND reaction_type = 1) AS likes,
            (SELECT COUNT(*) FROM reactions WHERE comment_id = c.comment_id AND reaction_type = 2) AS dislikes
        FROM comments c
        JOIN user u ON c.user_id = u.user_id
        WHERE c.post_id = ?
        ORDER BY c.created_at ASC
    `

	rows, err := r.DB.Query(query, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %v", err)
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		var updatedAt sql.NullTime

		err := rows.Scan(
			&comment.ID,
			&comment.Username,
			&comment.Content,
			&comment.CreatedAt,
			&updatedAt,
			&comment.Likes,
			&comment.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment row: %v", err)
		}

		if updatedAt.Valid {
			comment.UpdatedAt = &updatedAt.Time
		} else {
			comment.UpdatedAt = nil
		}

		comments = append(comments, comment)
	}

	// Check for errors from iterating over rows
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %v", err)
	}

	return comments, nil
}
