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
func (r *PostRepository) GetAllPosts() ([]*models.PostResponse, error) {
	// First, get all posts with basic information
	query := `
		SELECT p.post_id, p.user_id, u.username, p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		ORDER BY p.created_at DESC
	`

	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts: %v", err)
	}
	defer rows.Close()

	var posts []*models.PostResponse

	for rows.Next() {
		post := &models.PostResponse{}
		var userID string
		var updatedAt sql.NullTime

		err := rows.Scan(
			&post.ID, &userID, &post.Username, &post.Content, &post.CreatedAt, &updatedAt,
			&post.Comments, &post.Likes, &post.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post row: %v", err)
		}

		if updatedAt.Valid {
			t := updatedAt.Time
			post.UpdatedAt = &t
		}

		// Initialize empty categories array
		post.Categories = []models.Category{}

		// Get categories for this post
		categories, err := r.GetCategoriesForPost(post.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get categories for post: %v", err)
		}
		post.Categories = categories

		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating post rows: %v", err)
	}

	return posts, nil
}

// GetCategoriesForPost retrieves all categories for a specific post
func (r *PostRepository) GetCategoriesForPost(postID string) ([]models.Category, error) {
	query := `
		SELECT c.category_id, c.category_name
		FROM categories c
		JOIN post_categories pc ON c.category_id = pc.category_id
		WHERE pc.post_id = ?
		ORDER BY c.category_name
	`

	rows, err := r.DB.Query(query, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories for post: %v", err)
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(&category.ID, &category.Name)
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

// GetPostsByCategory retrieves all posts for a specific category
func (r *PostRepository) GetPostsByCategory(categoryID string) ([]*models.PostResponse, error) {
	query := `
		SELECT p.post_id, p.user_id, u.username, p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN post_categories pc ON p.post_id = pc.post_id
		WHERE pc.category_id = ?
		ORDER BY p.created_at DESC
	`

	rows, err := r.DB.Query(query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts by category: %v", err)
	}
	defer rows.Close()

	var posts []*models.PostResponse

	for rows.Next() {
		post := &models.PostResponse{}
		var userID string
		var updatedAt sql.NullTime

		err := rows.Scan(
			&post.ID, &userID, &post.Username, &post.Content, &post.CreatedAt, &updatedAt,
			&post.Comments, &post.Likes, &post.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post row: %v", err)
		}

		if updatedAt.Valid {
			t := updatedAt.Time
			post.UpdatedAt = &t
		}

		// Get categories for this post
		categories, err := r.GetCategoriesForPost(post.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get categories for post: %v", err)
		}
		post.Categories = categories

		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating post rows: %v", err)
	}

	return posts, nil
}

// GetPostByID retrieves a specific post by its ID
func (r *PostRepository) GetPostByID(postID string) (*models.SinglePostResponse, error) {
	// Get post details
	query := `
		SELECT p.post_id, p.user_id, u.username, p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		WHERE p.post_id = ?
	`

	post := &models.SinglePostResponse{}
	var userID string
	var updatedAt sql.NullTime
	var commentCount int

	err := r.DB.QueryRow(query, postID).Scan(
		&post.ID, &userID, &post.Username, &post.Content, &post.CreatedAt, &updatedAt,
		&commentCount, &post.Likes, &post.Dislikes,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %v", err)
	}

	if updatedAt.Valid {
		t := updatedAt.Time
		post.UpdatedAt = &t
	}

	// Get categories for this post
	categories, err := r.GetCategoriesForPost(postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories for post: %v", err)
	}
	post.Categories = categories

	// Initialize empty comments array
	post.Comments = []models.Comment{}

	// Get comments if there are any
	if commentCount > 0 {
		commentsQuery := `
			SELECT c.comment_id, u.username, c.content, c.created_at, c.updated_at,
				(SELECT COUNT(*) FROM reactions WHERE comment_id = c.comment_id AND reaction_type = 1) AS likes,
				(SELECT COUNT(*) FROM reactions WHERE comment_id = c.comment_id AND reaction_type = 2) AS dislikes
			FROM comments c
			JOIN user u ON c.user_id = u.user_id
			WHERE c.post_id = ?
			ORDER BY c.created_at ASC
		`

		commentRows, err := r.DB.Query(commentsQuery, postID)
		if err != nil {
			return nil, fmt.Errorf("failed to get comments: %v", err)
		}
		defer commentRows.Close()

		for commentRows.Next() {
			var comment models.Comment
			var commentUpdatedAt sql.NullTime

			err := commentRows.Scan(
				&comment.ID, &comment.Username, &comment.Content, &comment.CreatedAt, &commentUpdatedAt,
				&comment.Likes, &comment.Dislikes,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to scan comment row: %v", err)
			}

			if commentUpdatedAt.Valid {
				t := commentUpdatedAt.Time
				comment.UpdatedAt = &t
			}

			post.Comments = append(post.Comments, comment)
		}

		if err = commentRows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating comment rows: %v", err)
		}
	}

	return post, nil
}

// Create adds a new post with multiple categories
func (r *PostRepository) Create(postCreate models.PostCreate) (*models.PostResponse, error) {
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
		"INSERT INTO posts (post_id, user_id, content, created_at) VALUES (?, ?, ?, ?)",
		postID, postCreate.UserID, postCreate.Content, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert post: %v", err)
	}

	// Insert category associations
	for _, categoryID := range postCreate.CategoryIDs {
		_, err = tx.Exec(
			"INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)",
			postID, categoryID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert post category: %v", err)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Get username for response
	var username string
	err = r.DB.QueryRow("SELECT username FROM user WHERE user_id = ?", postCreate.UserID).Scan(&username)
	if err != nil {
		return nil, fmt.Errorf("failed to get username: %v", err)
	}

	// Get categories for response
	categories, err := r.GetCategoriesForPost(postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories for post: %v", err)
	}

	// Create response
	post := &models.PostResponse{
		ID:         postID,
		Username:   username,
		Content:    postCreate.Content,
		CreatedAt:  now,
		Comments:   0,
		Likes:      0,
		Dislikes:   0,
		Categories: categories,
	}

	return post, nil
}

// Update modifies an existing post
func (r *PostRepository) Update(postID, userID string, content string, categoryIDs []string) (*models.PostResponse, error) {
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

	// Update post content
	now := time.Now()
	_, err = tx.Exec(
		"UPDATE posts SET content = ?, updated_at = ? WHERE post_id = ?",
		content, now, postID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update post: %v", err)
	}

	// Only update categories if provided
	if categoryIDs != nil && len(categoryIDs) > 0 {
		// Delete existing category associations
		_, err = tx.Exec("DELETE FROM post_categories WHERE post_id = ?", postID)
		if err != nil {
			return nil, fmt.Errorf("failed to delete existing categories: %v", err)
		}

		// Insert new category associations
		for _, categoryID := range categoryIDs {
			_, err = tx.Exec(
				"INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)",
				postID, categoryID,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to insert post category: %v", err)
			}
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Get username
	var username string
	err = r.DB.QueryRow("SELECT username FROM user WHERE user_id = ?", userID).Scan(&username)
	if err != nil {
		return nil, fmt.Errorf("failed to get username: %v", err)
	}

	// Get categories for response
	categories, err := r.GetCategoriesForPost(postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories for post: %v", err)
	}

	// Get comment count, likes and dislikes
	var comments, likes, dislikes int
	err = r.DB.QueryRow(`
		SELECT 
			(SELECT COUNT(*) FROM comments WHERE post_id = ?) AS comment_count,
			(SELECT COUNT(*) FROM reactions WHERE post_id = ? AND reaction_type = 1) AS likes,
			(SELECT COUNT(*) FROM reactions WHERE post_id = ? AND reaction_type = 2) AS dislikes
	`, postID, postID, postID).Scan(&comments, &likes, &dislikes)
	if err != nil {
		return nil, fmt.Errorf("failed to get post stats: %v", err)
	}

	// Create response
	post := &models.PostResponse{
		ID:         postID,
		Username:   username,
		Content:    content,
		CreatedAt:  now, // This should be fetched from the database
		UpdatedAt:  &now,
		Comments:   comments,
		Likes:      likes,
		Dislikes:   dislikes,
		Categories: categories,
	}

	return post, nil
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

	// Delete post (cascade will handle comments, reactions and category associations)
	_, err = tx.Exec("DELETE FROM posts WHERE post_id = ?", postID)
	if err != nil {
		return fmt.Errorf("failed to delete post: %v", err)
	}

	// Commit transaction
	return tx.Commit()
}

func (r *PostRepository) GetPostsByUserID(userID string) ([]*models.PostResponse, error) {
	query := `
		SELECT p.post_id, p.user_id, u.username, p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts by user: %v", err)
	}
	defer rows.Close()

	var posts []*models.PostResponse

	for rows.Next() {
		post := &models.PostResponse{}
		var postUserID string
		var updatedAt sql.NullTime

		err := rows.Scan(
			&post.ID, &postUserID, &post.Username, &post.Content, &post.CreatedAt, &updatedAt,
			&post.Comments, &post.Likes, &post.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post row: %v", err)
		}

		if updatedAt.Valid {
			t := updatedAt.Time
			post.UpdatedAt = &t
		}

		// Get categories for this post
		categories, err := r.GetCategoriesForPost(post.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get categories for post: %v", err)
		}
		post.Categories = categories

		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating post rows: %v", err)
	}

	return posts, nil
}

// GetLikedPostsByUserID retrieves all posts liked by a specific user
func (r *PostRepository) GetLikedPostsByUserID(userID string) ([]*models.PostResponse, error) {
	query := `
		SELECT p.post_id, p.user_id, u.username, p.content, p.created_at, p.updated_at,
		       (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comment_count,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
		       (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		JOIN reactions r ON p.post_id = r.post_id
		WHERE r.user_id = ? AND r.reaction_type = 1
		ORDER BY p.created_at DESC
	`

	rows, err := r.DB.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query liked posts: %v", err)
	}
	defer rows.Close()

	var posts []*models.PostResponse

	for rows.Next() {
		post := &models.PostResponse{}
		var postUserID string
		var updatedAt sql.NullTime

		err := rows.Scan(
			&post.ID, &postUserID, &post.Username, &post.Content, &post.CreatedAt, &updatedAt,
			&post.Comments, &post.Likes, &post.Dislikes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post row: %v", err)
		}

		if updatedAt.Valid {
			t := updatedAt.Time
			post.UpdatedAt = &t
		}

		// Get categories for this post
		categories, err := r.GetCategoriesForPost(post.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get categories for post: %v", err)
		}
		post.Categories = categories

		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating post rows: %v", err)
	}

	return posts, nil
}
