package repository

import (
	"database/sql"
	"fmt"
	"time"

	"forum/models"
	"forum/utils"
)

// PostRepository handles database operations for posts
type PostRepository struct {
	DB *sql.DB
}

// NewPostRepository creates a new PostRepository
func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{
		DB: db,
	}
}

// GetAll retrieves all posts, with optional filtering
// Filters can include category_id, user_id, and include posts the user has liked
func (r *PostRepository) GetAll(filter map[string]interface{}) ([]*models.Post, error) {
	// Base query
	query := `
		SELECT p.post_id, p.user_id, p.category_id, p.content, p.created_at, p.updated_at, 
		       u.username, c.category_name,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) as likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) as dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
	`

	// Apply filters
	var conditions []string
	var args []interface{}

	// Check for category filter
	if categoryID, ok := filter["category_id"]; ok && categoryID != "" {
		conditions = append(conditions, "p.category_id = ?")
		args = append(args, categoryID)
	}

	// Check for user filter (posts created by a specific user)
	if userID, ok := filter["user_id"]; ok && userID != "" {
		conditions = append(conditions, "p.user_id = ?")
		args = append(args, userID)
	}

	// Add WHERE clause if needed
	if len(conditions) > 0 {
		query += " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			query += " AND " + conditions[i]
		}
	}

	// Add ORDER BY clause
	query += " ORDER BY p.created_at DESC"

	// Execute query
	rows, err := r.DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("error querying posts: %v", err)
	}
	defer rows.Close()

	// Parse results
	var posts []*models.Post
	for rows.Next() {
		var post models.Post
		var createdAt string
		var updatedAt sql.NullString

		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.CategoryID,
			&post.Content,
			&createdAt,
			&updatedAt,
			&post.Username,
			&post.CategoryName,
			&post.Likes,
			&post.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("error scanning post row: %v", err)
		}

		// Parse timestamps
		post.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
		if err != nil {
			return nil, fmt.Errorf("error parsing created_at timestamp: %v", err)
		}

		if updatedAt.Valid {
			parsed, err := time.Parse("2006-01-02 15:04:05", updatedAt.String)
			if err != nil {
				return nil, fmt.Errorf("error parsing updated_at timestamp: %v", err)
			}
			post.UpdatedAt = &parsed
		}

		posts = append(posts, &post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating post rows: %v", err)
	}

	return posts, nil
}

// Create creates a new post
func (r *PostRepository) Create(post models.PostCreate) (*models.Post, error) {
	// Begin transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("error starting transaction: %v", err)
	}
	defer tx.Rollback()

	// Generate UUID for new post
	postID := utils.GenerateUUID()
	now := time.Now()

	// Insert post
	_, err = tx.Exec(
		"INSERT INTO posts (post_id, user_id, category_id, content, created_at) VALUES (?, ?, ?, ?, ?)",
		postID, post.UserID, post.CategoryID, post.Content, now,
	)
	if err != nil {
		return nil, fmt.Errorf("error inserting post: %v", err)
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("error committing transaction: %v", err)
	}

	// Get the created post
	var createdPost models.Post
	var createdAt string
	var updatedAt sql.NullString

	query := `
		SELECT p.post_id, p.user_id, p.category_id, p.content, p.created_at, p.updated_at, 
		       u.username, c.category_name,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) as likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) as dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		WHERE p.post_id = ?
	`

	err = r.DB.QueryRow(query, postID).Scan(
		&createdPost.ID,
		&createdPost.UserID,
		&createdPost.CategoryID,
		&createdPost.Content,
		&createdAt,
		&updatedAt,
		&createdPost.Username,
		&createdPost.CategoryName,
		&createdPost.Likes,
		&createdPost.Dislikes,
	)
	if err != nil {
		return nil, fmt.Errorf("error retrieving created post: %v", err)
	}

	// Parse timestamps
	createdPost.CreatedAt, err = time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		return nil, fmt.Errorf("error parsing created_at timestamp: %v", err)
	}

	if updatedAt.Valid {
		parsed, err := time.Parse("2006-01-02 15:04:05", updatedAt.String)
		if err != nil {
			return nil, fmt.Errorf("error parsing updated_at timestamp: %v", err)
		}
		createdPost.UpdatedAt = &parsed
	}

	return &createdPost, nil
}
