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

// GetAll retrieves all posts without filtering
func (r *PostRepository) GetAll(filter map[string]interface{}) ([]*models.Post, error) {
	// Simplified query to get all posts
	query := `
		SELECT p.post_id, p.user_id, p.category_id, p.content, p.created_at, p.updated_at, 
		       u.username, c.category_name,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) as likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) as dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		ORDER BY p.created_at DESC
	`

	// Execute query
	rows, err := r.DB.Query(query)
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

		// Parse created_at with flexible time formats
		post.CreatedAt, err = utils.ParseTime(createdAt)
		if err != nil {
			return nil, fmt.Errorf("error parsing created_at timestamp '%s': %v", createdAt, err)
		}

		// Parse updated_at if it exists
		if updatedAt.Valid {
			parsed, err := utils.ParseTime(updatedAt.String)
			if err != nil {
				return nil, fmt.Errorf("error parsing updated_at timestamp '%s': %v", updatedAt.String, err)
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
	CreationDate := time.Now()

	// Insert post
	_, err = tx.Exec(
		"INSERT INTO posts (post_id, user_id, category_id, content, created_at) VALUES (?, ?, ?, ?, ?)",
		postID, post.UserID, post.CategoryID, post.Content, CreationDate,
	)
	if err != nil {
		return nil, fmt.Errorf("error inserting post: %v", err)
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("error committing transaction: %v", err)
	}

	// Instead of a complex JOIN query, just return a basic post object
	createdPost := &models.Post{
		ID:           postID,
		UserID:       post.UserID,
		CategoryID:   post.CategoryID,
		CategoryName: "",
		Content:      post.Content,
		CreatedAt:    CreationDate,
		Comments:     0,
		Likes:        0,
		Dislikes:     0,
	}

	return createdPost, nil
}


// GetByID retrieves a specific post by its ID
func (r *PostRepository) GetPostByID(postID string) (*models.Post, error) {
    // Query to get a specific post with all its details
    query := `
        SELECT p.post_id, p.user_id, p.category_id, p.content, p.created_at, p.updated_at, 
               u.username, c.category_name,
               (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) as comment_count,
               (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) as likes,
               (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) as dislikes
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        JOIN categories c ON p.category_id = c.category_id
        WHERE p.post_id = ?
    `

    // Execute query with postID parameter
    var post models.Post
    var createdAt string
    var updatedAt sql.NullString
    
    err := r.DB.QueryRow(query, postID).Scan(
        &post.ID,
        &post.UserID,
        &post.CategoryID,
        &post.Content,
        &createdAt,
        &updatedAt,
        &post.Username,
        &post.CategoryName,
        &post.Comments,
        &post.Likes,
        &post.Dislikes,
    )
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("post not found with ID: %s", postID)
        }
        return nil, fmt.Errorf("error retrieving post: %v", err)
    }

    // Parse created_at timestamp
    post.CreatedAt, err = utils.ParseTime(createdAt)
    if err != nil {
        return nil, fmt.Errorf("error parsing created_at timestamp '%s': %v", createdAt, err)
    }

    // Parse updated_at if it exists
    if updatedAt.Valid {
        parsed, err := utils.ParseTime(updatedAt.String)
        if err != nil {
            return nil, fmt.Errorf("error parsing updated_at timestamp '%s': %v", updatedAt.String, err)
        }
        post.UpdatedAt = &parsed
    }

    return &post, nil
}
