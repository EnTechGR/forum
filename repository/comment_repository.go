package repository

import (
	"database/sql"
	"fmt"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/models"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

// CommentRepository handles comment-related database operations
type CommentRepository struct {
	DB *sql.DB
}

// NewCommentRepository creates a new CommentRepository
func NewCommentRepository(db *sql.DB) *CommentRepository {
	return &CommentRepository{DB: db}
}

// GetCommentsByPostID retrieves all comments for a specific post
func (r *CommentRepository) GetCommentsByPostID(postID string) ([]models.Comment, error) {
	// Verify post exists
	var postExists bool
	err := r.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM posts WHERE post_id = ?)", postID).Scan(&postExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check post existence: %v", err)
	}
	if !postExists {
		return nil, config.ErrPostNotFound
	}

	query := `
		SELECT c.comment_id, u.username, c.content, c.created_at, c.updated_at,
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
			&comment.ID, &comment.Username, &comment.Content, &comment.CreatedAt, &updatedAt,
			&comment.Likes, &comment.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment row: %v", err)
		}

		if updatedAt.Valid {
			t := updatedAt.Time
			comment.UpdatedAt = &t
		}

		comments = append(comments, comment)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating comment rows: %v", err)
	}

	return comments, nil
}

// GetCommentByID retrieves a specific comment by its ID
func (r *CommentRepository) GetCommentByID(commentID string) (*models.Comment, error) {
	query := `
		SELECT c.comment_id, u.username, c.content, c.created_at, c.updated_at,
		       (SELECT COUNT(*) FROM reactions WHERE comment_id = c.comment_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE comment_id = c.comment_id AND reaction_type = 2) AS dislikes
		FROM comments c
		JOIN user u ON c.user_id = u.user_id
		WHERE c.comment_id = ?
	`

	var comment models.Comment
	var updatedAt sql.NullTime

	err := r.DB.QueryRow(query, commentID).Scan(
		&comment.ID, &comment.Username, &comment.Content, &comment.CreatedAt, &updatedAt,
		&comment.Likes, &comment.Dislikes,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, config.ErrCommentNotFound
		}
		return nil, fmt.Errorf("failed to query comment: %v", err)
	}

	if updatedAt.Valid {
		t := updatedAt.Time
		comment.UpdatedAt = &t
	}

	return &comment, nil
}

// IsCommentOwner checks if a user owns a comment
func (r *CommentRepository) IsCommentOwner(commentID, userID string) (bool, error) {
	var count int
	err := r.DB.QueryRow(
		"SELECT COUNT(*) FROM comments WHERE comment_id = ? AND user_id = ?",
		commentID, userID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check comment ownership: %v", err)
	}

	return count > 0, nil
}

// Create adds a new comment to a post
func (r *CommentRepository) Create(userID, postID, content string) (*models.Comment, error) {
	// Begin transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Verify post exists
	var postExists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM posts WHERE post_id = ?)", postID).Scan(&postExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check post existence: %v", err)
	}
	if !postExists {
		return nil, config.ErrPostNotFound
	}

	// Verify content length
	err = utils.ValidateContent(content)
	if err != nil {
		return nil, err
	}

	// Generate comment ID and set timestamps
	commentID := utils.GenerateUUID()
	now := time.Now()

	// Insert comment
	_, err = tx.Exec(
		"INSERT INTO comments (comment_id, post_id, user_id, content, created_at) VALUES (?, ?, ?, ?, ?)",
		commentID, postID, userID, content, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert comment: %v", err)
	}

	// Get username
	var username string
	err = tx.QueryRow("SELECT username FROM user WHERE user_id = ?", userID).Scan(&username)
	if err != nil {
		return nil, fmt.Errorf("failed to get username: %v", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Create a comment object to return
	comment := &models.Comment{
		ID:        commentID,
		Username:  username,
		Content:   content,
		CreatedAt: now,
		Likes:     0,
		Dislikes:  0,
	}

	return comment, nil
}

// Update modifies an existing comment
func (r *CommentRepository) Update(commentID, userID, content string) (*models.Comment, error) {
	// Begin transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Verify content length
	err = utils.ValidateContent(content)
	if err != nil {
		return nil, err
	}

	// Check if comment exists and belongs to user
	var count int
	err = tx.QueryRow(
		"SELECT COUNT(*) FROM comments WHERE comment_id = ? AND user_id = ?",
		commentID, userID,
	).Scan(&count)
	if err != nil {
		return nil, fmt.Errorf("failed to check comment ownership: %v", err)
	}

	if count == 0 {
		return nil, config.ErrCommentNotOwned
	}

	// Update comment
	now := time.Now()
	_, err = tx.Exec(
		"UPDATE comments SET content = ?, updated_at = ? WHERE comment_id = ?",
		content, now, commentID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update comment: %v", err)
	}

	// Get username
	var username string
	err = tx.QueryRow("SELECT username FROM user WHERE user_id = ?", userID).Scan(&username)
	if err != nil {
		return nil, fmt.Errorf("failed to get username: %v", err)
	}

	// Get created_at time
	var createdAt time.Time
	err = tx.QueryRow("SELECT created_at FROM comments WHERE comment_id = ?", commentID).Scan(&createdAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get created time: %v", err)
	}

	// Get likes and dislikes
	var likes, dislikes int
	err = tx.QueryRow(`
		SELECT 
			(SELECT COUNT(*) FROM reactions WHERE comment_id = ? AND reaction_type = 1) AS likes,
			(SELECT COUNT(*) FROM reactions WHERE comment_id = ? AND reaction_type = 2) AS dislikes
	`, commentID, commentID).Scan(&likes, &dislikes)
	if err != nil {
		return nil, fmt.Errorf("failed to get comment reaction counts: %v", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Prepare result
	comment := &models.Comment{
		ID:        commentID,
		Username:  username,
		Content:   content,
		CreatedAt: createdAt,
		UpdatedAt: &now,
		Likes:     likes,
		Dislikes:  dislikes,
	}

	return comment, nil
}

// Delete removes a comment
func (r *CommentRepository) Delete(commentID, userID string) error {
	// Begin transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Check if comment exists and belongs to user
	var count int
	err = tx.QueryRow(
		"SELECT COUNT(*) FROM comments WHERE comment_id = ? AND user_id = ?",
		commentID, userID,
	).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check comment ownership: %v", err)
	}

	if count == 0 {
		return config.ErrCommentNotOwned
	}

	// Delete comment (cascade will handle reactions)
	_, err = tx.Exec("DELETE FROM comments WHERE comment_id = ?", commentID)
	if err != nil {
		return fmt.Errorf("failed to delete comment: %v", err)
	}

	// Commit transaction
	return tx.Commit()
}
