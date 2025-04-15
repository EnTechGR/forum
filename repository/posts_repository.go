package repository

import (
	"database/sql"
	"fmt"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/models"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

// PostRepository handles post-related database operations
type PostRepository struct {
	DB *sql.DB
}

// NewPostRepository creates a new PostRepository
func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{DB: db}
}

// GetAllPosts retrieves all posts
func (r *PostRepository) GetAllPosts() ([]*models.Post, error) {
	query := `
		SELECT p.post_id, p.user_id, u.username, p.category_id, c.category_name, 
		       p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		ORDER BY p.created_at DESC
	`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts: %v", err)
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

// GetPostsByCategory retrieves all posts for a specific category
func (r *PostRepository) GetPostsByCategory(categoryID string) ([]*models.Post, error) {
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

// GetPostByID retrieves a specific post by its ID
func (r *PostRepository) GetPostByID(postID string) (*models.Post, error) {
	query := `
		SELECT p.post_id, p.user_id, u.username, p.category_id, c.category_name, 
		       p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		WHERE p.post_id = ?
	`

	post := &models.Post{}
	var updatedAt sql.NullTime

	err := r.DB.QueryRow(query, postID).Scan(
		&post.ID, &post.UserID, &post.Username, &post.CategoryID, &post.CategoryName,
		&post.Content, &post.CreatedAt, &updatedAt,
		&post.Comments, &post.Likes, &post.Dislikes,
	)
	if err != nil {
		return nil, err
	}

	if updatedAt.Valid {
		t := updatedAt.Time
		post.UpdatedAt = &t
	}

	return post, nil
}

// Create adds a new post
func (r *PostRepository) Create(postCreate models.PostCreate) (*models.Post, error) {
	// Begin transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Generate post ID and set timestamps
	postID := utils.GenerateUUID()
	now := time.Now()

	// Insert post
	_, err = tx.Exec(
		"INSERT INTO posts (post_id, user_id, category_id, content, created_at) VALUES (?, ?, ?, ?, ?)",
		postID, postCreate.UserID, postCreate.CategoryID, postCreate.Content, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert post: %v", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Retrieve the newly created post with all details
	query := `
		SELECT p.post_id, p.user_id, u.username, p.category_id, c.category_name, 
		       p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		WHERE p.post_id = ?
	`

	resultPost := &models.Post{}
	var updatedAt sql.NullTime

	err = r.DB.QueryRow(query, postID).Scan(
		&resultPost.ID, &resultPost.UserID, &resultPost.Username, &resultPost.CategoryID, &resultPost.CategoryName,
		&resultPost.Content, &resultPost.CreatedAt, &updatedAt,
		&resultPost.Comments, &resultPost.Likes, &resultPost.Dislikes,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get created post: %v", err)
	}

	if updatedAt.Valid {
		t := updatedAt.Time
		resultPost.UpdatedAt = &t
	}

	return resultPost, nil
}

func (r *PostRepository) Update(postID, userID, content string) (*models.Post, error) {
	// Begin transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Check if post exists and belongs to user
	var count int
	err = tx.QueryRow(
		"SELECT COUNT(*) FROM posts WHERE post_id = ? AND user_id = ?",
		postID, userID,
	).Scan(&count)
	if err != nil {
		return nil, fmt.Errorf("failed to check post ownership: %v", err)
	}

	if count == 0 {
		return nil, fmt.Errorf("post not found or not owned by user")
	}

	// Update post
	now := time.Now()
	_, err = tx.Exec(
		"UPDATE posts SET content = ?, updated_at = ? WHERE post_id = ?",
		content, now, postID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update post: %v", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Retrieve the updated post
	query := `
		SELECT p.post_id, p.user_id, u.username, p.category_id, c.category_name, 
		       p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN categories c ON p.category_id = c.category_id
		WHERE p.post_id = ?
	`

	resultPost := &models.Post{}
	var updatedAt sql.NullTime

	err = r.DB.QueryRow(query, postID).Scan(
		&resultPost.ID, &resultPost.UserID, &resultPost.Username, &resultPost.CategoryID, &resultPost.CategoryName,
		&resultPost.Content, &resultPost.CreatedAt, &updatedAt,
		&resultPost.Comments, &resultPost.Likes, &resultPost.Dislikes,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated post: %v", err)
	}

	if updatedAt.Valid {
		t := updatedAt.Time
		resultPost.UpdatedAt = &t
	}

	return resultPost, nil
}

// Delete removes a post
func (r *PostRepository) Delete(postID, userID string) error {
	// Begin transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Check if post exists and belongs to user
	var count int
	err = tx.QueryRow(
		"SELECT COUNT(*) FROM posts WHERE post_id = ? AND user_id = ?",
		postID, userID,
	).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to check post ownership: %v", err)
	}

	if count == 0 {
		return fmt.Errorf("post not found or not owned by user")
	}

	// Delete post (cascade will handle comments and reactions)
	_, err = tx.Exec("DELETE FROM posts WHERE post_id = ?", postID)
	if err != nil {
		return fmt.Errorf("failed to delete post: %v", err)
	}

	// Commit transaction
	return tx.Commit()
}
