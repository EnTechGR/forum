package repositories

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

// GetPostWithComments retrieves a post by its ID along with all its comments
func (r *PostRepository) GetPostWithComments(postID string) (*models.SinglePostResponse, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// First, get the post details with reaction counts
	postQuery := `
		SELECT 
			p.post_id, 
			u.username, 
			c.category_name, 
			p.content, 
			p.created_at, 
			p.updated_at,
			(SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
			(SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes,
			(SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		WHERE p.post_id = ?
	`

	var singlePost models.SinglePostResponse
	var updatedAt sql.NullTime

	err = tx.QueryRow(postQuery, postID).Scan(
		&singlePost.ID,
		&singlePost.Username,
		&singlePost.CategoryName,
		&singlePost.Content,
		&singlePost.CreatedAt,
		&updatedAt,
		&singlePost.Likes,
		&singlePost.Dislikes,
		&singlePost.CommentCount,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("post not found")
		}
		return nil, fmt.Errorf("failed to retrieve post: %v", err)
	}

	if updatedAt.Valid {
		singlePost.UpdatedAt = &updatedAt.Time
	}

	// Now, get all comments for this post
	commentsQuery := `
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

	rows, err := tx.Query(commentsQuery, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %v", err)
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		var commentUpdatedAt sql.NullTime

		err := rows.Scan(
			&comment.ID,
			&comment.Username,
			&comment.Content,
			&comment.CreatedAt,
			&commentUpdatedAt,
			&comment.Likes,
			&comment.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comment row: %v", err)
		}

		if commentUpdatedAt.Valid {
			comment.UpdatedAt = &commentUpdatedAt.Time
		}

		comments = append(comments, comment)
	}

	// Check for errors from iterating over rows
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over comment rows: %v", err)
	}

	// Assign comments to the post
	singlePost.Comments = comments

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return &singlePost, nil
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
