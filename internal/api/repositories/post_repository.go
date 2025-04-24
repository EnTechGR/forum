package repositories

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/utils"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

type PostRepository struct {
	DB *sql.DB
}

// NewPostRepository creates a new PostRepository
func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{DB: db}
}

// Create creates a new post with multiple categories
func (r *PostRepository) Create(userID, username string, categoryIDs []string, content string) (*models.PostResponse, error) {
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

	// Insert the new post (without category_id)
	_, err = tx.Exec(
		"INSERT INTO posts (post_id, user_id, content, created_at) VALUES (?, ?, ?, ?)",
		postID, userID, content, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to insert post: %v", err)
	}

	// Insert entries into post_categories for each category
	for _, categoryID := range categoryIDs {
		_, err = tx.Exec(
			"INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)",
			postID, categoryID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to associate category: %v", err)
		}
	}

	// Get all categories for the post
	var categories []models.Category
	categoriesQuery := `
        SELECT c.category_id, c.category_name 
        FROM categories c
        JOIN post_categories pc ON c.category_id = pc.category_id
        WHERE pc.post_id = ?
    `

	rows, err := tx.Query(categoriesQuery, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var category models.Category
		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, fmt.Errorf("failed to scan category: %v", err)
		}
		categories = append(categories, category)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating categories: %v", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Return the post response
	postResponse := &models.PostResponse{
		ID:         postID,
		Username:   username,
		Categories: categories,
		Content:    content,
		CreatedAt:  now,
		UpdatedAt:  nil,
		Likes:      0,
		Dislikes:   0,
		Comments:   0,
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

	// First, get basic post information
	query := `
        SELECT 
            p.post_id, 
            u.username, 
            p.content, 
            p.created_at, 
            p.updated_at,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes,
            (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comments
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        ORDER BY p.created_at DESC
    `

	rows, err := tx.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts: %v", err)
	}
	defer rows.Close()

	var posts []models.PostResponse
	postIDMap := make(map[string]int) // Map to track post indices

	for rows.Next() {
		var post models.PostResponse
		var updatedAt sql.NullTime
		var postID string

		err := rows.Scan(
			&postID,
			&post.Username,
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

		post.ID = postID
		post.Categories = []models.Category{} // Initialize empty categories array

		if updatedAt.Valid {
			post.UpdatedAt = &updatedAt.Time
		} else {
			post.UpdatedAt = nil
		}

		posts = append(posts, post)
		postIDMap[postID] = len(posts) - 1 // Store the index position
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Now get categories for all posts
	if len(posts) > 0 {
		categoryQuery := `
            SELECT pc.post_id, c.category_id, c.category_name
            FROM post_categories pc
            JOIN categories c ON pc.category_id = c.category_id
            WHERE pc.post_id IN (SELECT post_id FROM posts)
            ORDER BY c.category_name
        `

		catRows, err := tx.Query(categoryQuery)
		if err != nil {
			return nil, fmt.Errorf("failed to query categories: %v", err)
		}
		defer catRows.Close()

		for catRows.Next() {
			var postID string
			var category models.Category

			if err := catRows.Scan(&postID, &category.ID, &category.Name); err != nil {
				return nil, fmt.Errorf("failed to scan category row: %v", err)
			}

			// Add category to the appropriate post
			if idx, exists := postIDMap[postID]; exists {
				posts[idx].Categories = append(posts[idx].Categories, category)
			}
		}

		if err = catRows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating over category rows: %v", err)
		}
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
            p.content, 
            p.created_at, 
            p.updated_at,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        WHERE p.post_id = ?
    `

	var singlePost models.SinglePostResponse
	var updatedAt sql.NullTime

	err = tx.QueryRow(postQuery, postID).Scan(
		&singlePost.ID,
		&singlePost.Username,
		&singlePost.Content,
		&singlePost.CreatedAt,
		&updatedAt,
		&singlePost.Likes,
		&singlePost.Dislikes,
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

	// Get categories for this post
	categoriesQuery := `
        SELECT c.category_id, c.category_name
        FROM categories c
        JOIN post_categories pc ON c.category_id = pc.category_id
        WHERE pc.post_id = ?
        ORDER BY c.category_name
    `

	catRows, err := tx.Query(categoriesQuery, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %v", err)
	}
	defer catRows.Close()

	var categories []models.Category
	for catRows.Next() {
		var category models.Category
		if err := catRows.Scan(&category.ID, &category.Name); err != nil {
			return nil, fmt.Errorf("failed to scan category row: %v", err)
		}
		categories = append(categories, category)
	}

	if err = catRows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over category rows: %v", err)
	}

	singlePost.Categories = categories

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

	commentRows, err := tx.Query(commentsQuery, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to query comments: %v", err)
	}
	defer commentRows.Close()

	var comments []models.Comment
	for commentRows.Next() {
		var comment models.Comment
		var commentUpdatedAt sql.NullTime

		err := commentRows.Scan(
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

	if err = commentRows.Err(); err != nil {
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

	// Query posts that have the specified category
	query := `
        SELECT 
            p.post_id, 
            u.username, 
            p.content, 
            p.created_at, 
            p.updated_at,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes,
            (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comments
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        JOIN post_categories pc ON p.post_id = pc.post_id
        WHERE pc.category_id = ?
        GROUP BY p.post_id
        ORDER BY p.created_at DESC
    `

	rows, err := tx.Query(query, categoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts by category: %v", err)
	}
	defer rows.Close()

	var posts []models.PostResponse
	postIDMap := make(map[string]int) // Map to track post indices

	for rows.Next() {
		var post models.PostResponse
		var updatedAt sql.NullTime
		var postID string

		err := rows.Scan(
			&postID,
			&post.Username,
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

		post.ID = postID
		post.Categories = []models.Category{} // Initialize empty categories array

		if updatedAt.Valid {
			post.UpdatedAt = &updatedAt.Time
		} else {
			post.UpdatedAt = nil
		}

		posts = append(posts, post)
		postIDMap[postID] = len(posts) - 1 // Store the index position
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Now get all categories for the posts
	if len(posts) > 0 {
		// Extract post IDs for the IN clause
		var postIDs []string
		for id := range postIDMap {
			postIDs = append(postIDs, id)
		}

		// Create a placeholder string for the IN clause
		placeholders := "?" + strings.Repeat(",?", len(postIDs)-1)

		categoryQuery := fmt.Sprintf(`
            SELECT pc.post_id, c.category_id, c.category_name
            FROM post_categories pc
            JOIN categories c ON pc.category_id = c.category_id
            WHERE pc.post_id IN (%s)
            ORDER BY c.category_name
        `, placeholders)

		// Create args slice for the query
		args := make([]interface{}, len(postIDs))
		for i, id := range postIDs {
			args[i] = id
		}

		catRows, err := tx.Query(categoryQuery, args...)
		if err != nil {
			return nil, fmt.Errorf("failed to query categories: %v", err)
		}
		defer catRows.Close()

		for catRows.Next() {
			var postID string
			var category models.Category

			if err := catRows.Scan(&postID, &category.ID, &category.Name); err != nil {
				return nil, fmt.Errorf("failed to scan category row: %v", err)
			}

			// Add category to the appropriate post
			if idx, exists := postIDMap[postID]; exists {
				posts[idx].Categories = append(posts[idx].Categories, category)
			}
		}

		if err = catRows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating over category rows: %v", err)
		}
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return posts, nil
}

// GetPostsByUser retrieves all posts created by a specific user
func (r *PostRepository) GetPostsByUser(userID string) ([]models.PostResponse, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Query posts by the specified user
	query := `
        SELECT 
            p.post_id, 
            u.username, 
            p.content, 
            p.created_at, 
            p.updated_at,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes,
            (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comments
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        WHERE p.user_id = ?
        ORDER BY p.created_at DESC
    `

	rows, err := tx.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query posts by user: %v", err)
	}
	defer rows.Close()

	var posts []models.PostResponse
	postIDMap := make(map[string]int) // Map to track post indices

	for rows.Next() {
		var post models.PostResponse
		var updatedAt sql.NullTime
		var postID string

		err := rows.Scan(
			&postID,
			&post.Username,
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

		post.ID = postID
		post.Categories = []models.Category{} // Initialize empty categories array

		if updatedAt.Valid {
			post.UpdatedAt = &updatedAt.Time
		} else {
			post.UpdatedAt = nil
		}

		posts = append(posts, post)
		postIDMap[postID] = len(posts) - 1 // Store the index position
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Now get categories for all posts
	if len(posts) > 0 {
		// Extract post IDs for the IN clause
		var postIDs []string
		for id := range postIDMap {
			postIDs = append(postIDs, id)
		}

		// Create a placeholder string for the IN clause
		placeholders := "?" + strings.Repeat(",?", len(postIDs)-1)

		categoryQuery := fmt.Sprintf(`
            SELECT pc.post_id, c.category_id, c.category_name
            FROM post_categories pc
            JOIN categories c ON pc.category_id = c.category_id
            WHERE pc.post_id IN (%s)
            ORDER BY c.category_name
        `, placeholders)

		// Create args slice for the query
		args := make([]interface{}, len(postIDs))
		for i, id := range postIDs {
			args[i] = id
		}

		catRows, err := tx.Query(categoryQuery, args...)
		if err != nil {
			return nil, fmt.Errorf("failed to query categories: %v", err)
		}
		defer catRows.Close()

		for catRows.Next() {
			var postID string
			var category models.Category

			if err := catRows.Scan(&postID, &category.ID, &category.Name); err != nil {
				return nil, fmt.Errorf("failed to scan category row: %v", err)
			}

			// Add category to the appropriate post
			if idx, exists := postIDMap[postID]; exists {
				posts[idx].Categories = append(posts[idx].Categories, category)
			}
		}

		if err = catRows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating over category rows: %v", err)
		}
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return posts, nil
}

// GetLikedPostsByUser retrieves all posts liked by a specific user
func (r *PostRepository) GetLikedPostsByUser(userID string) ([]models.PostResponse, error) {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Query posts liked by the specified user
	query := `
        SELECT 
            p.post_id, 
            u.username, 
            p.content, 
            p.created_at, 
            p.updated_at,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 1) AS likes,
            (SELECT COUNT(*) FROM reactions WHERE post_id = p.post_id AND reaction_type = 2) AS dislikes,
            (SELECT COUNT(*) FROM comments WHERE post_id = p.post_id) AS comments
        FROM posts p
        JOIN user u ON p.user_id = u.user_id
        JOIN reactions r ON p.post_id = r.post_id
        WHERE r.user_id = ? AND r.reaction_type = 1 AND r.comment_id IS NULL
        ORDER BY p.created_at DESC
    `

	rows, err := tx.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query liked posts: %v", err)
	}
	defer rows.Close()

	var posts []models.PostResponse
	postIDMap := make(map[string]int) // Map to track post indices

	for rows.Next() {
		var post models.PostResponse
		var updatedAt sql.NullTime
		var postID string

		err := rows.Scan(
			&postID,
			&post.Username,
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

		post.ID = postID
		post.Categories = []models.Category{} // Initialize empty categories array

		if updatedAt.Valid {
			post.UpdatedAt = &updatedAt.Time
		} else {
			post.UpdatedAt = nil
		}

		posts = append(posts, post)
		postIDMap[postID] = len(posts) - 1 // Store the index position
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating over rows: %v", err)
	}

	// Now get categories for all posts
	if len(posts) > 0 {
		// Extract post IDs for the IN clause
		var postIDs []string
		for id := range postIDMap {
			postIDs = append(postIDs, id)
		}

		// Create a placeholder string for the IN clause
		placeholders := "?" + strings.Repeat(",?", len(postIDs)-1)

		categoryQuery := fmt.Sprintf(`
            SELECT pc.post_id, c.category_id, c.category_name
            FROM post_categories pc
            JOIN categories c ON pc.category_id = c.category_id
            WHERE pc.post_id IN (%s)
            ORDER BY c.category_name
        `, placeholders)

		// Create args slice for the query
		args := make([]interface{}, len(postIDs))
		for i, id := range postIDs {
			args[i] = id
		}

		catRows, err := tx.Query(categoryQuery, args...)
		if err != nil {
			return nil, fmt.Errorf("failed to query categories: %v", err)
		}
		defer catRows.Close()

		for catRows.Next() {
			var postID string
			var category models.Category

			if err := catRows.Scan(&postID, &category.ID, &category.Name); err != nil {
				return nil, fmt.Errorf("failed to scan category row: %v", err)
			}

			// Add category to the appropriate post
			if idx, exists := postIDMap[postID]; exists {
				posts[idx].Categories = append(posts[idx].Categories, category)
			}
		}

		if err = catRows.Err(); err != nil {
			return nil, fmt.Errorf("error iterating over category rows: %v", err)
		}
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return posts, nil
}
