// repository/post_repository.go
package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid" // or "github.com/google/uuid" depending on which you're using
	"forum/models"
)

type PostRepository struct {
	DB *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{DB: db}
}

func (r *PostRepository) CreatePost(userID string, input models.PostInput) (models.Post, error) {
	postID, err := uuid.NewV7()
	if err != nil {
		return models.Post{}, err
	}

	now := time.Now()
	post := models.Post{
		PostID:     postID.String(),
		UserID:     userID,
		CategoryID: input.CategoryID,
		Content:    input.Content,
		CreatedAt:  now,
	}

	_, err = r.DB.Exec(
		"INSERT INTO posts (post_id, user_id, category_id, content, created_at) VALUES (?, ?, ?, ?, ?)",
		post.PostID, post.UserID, post.CategoryID, post.Content, post.CreatedAt,
	)
	if err != nil {
		return models.Post{}, err
	}

	return post, nil
}

func (r *PostRepository) GetPostByID(postID string) (models.Post, error) {
	var post models.Post
	var updatedAtStr sql.NullString

	err := r.DB.QueryRow(
		"SELECT post_id, user_id, category_id, content, created_at, updated_at FROM posts WHERE post_id = ?",
		postID,
	).Scan(&post.PostID, &post.UserID, &post.CategoryID, &post.Content, &post.CreatedAt, &updatedAtStr)

	if err != nil {
		return models.Post{}, err
	}

	if updatedAtStr.Valid {
		updatedAt, err := time.Parse(time.RFC3339, updatedAtStr.String)
		if err == nil {
			post.UpdatedAt = &updatedAt
		}
	}

	return post, nil
}

func (r *PostRepository) GetPostsByUserID(userID string) ([]models.Post, error) {
	rows, err := r.DB.Query(
		"SELECT post_id, user_id, category_id, content, created_at, updated_at FROM posts WHERE user_id = ? ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		var updatedAtStr sql.NullString

		err := rows.Scan(&post.PostID, &post.UserID, &post.CategoryID, &post.Content, &post.CreatedAt, &updatedAtStr)
		if err != nil {
			return nil, err
		}

		if updatedAtStr.Valid {
			updatedAt, err := time.Parse(time.RFC3339, updatedAtStr.String)
			if err == nil {
				post.UpdatedAt = &updatedAt
			}
		}

		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostRepository) GetPostsByCategory(categoryID string) ([]models.Post, error) {
	rows, err := r.DB.Query(
		"SELECT post_id, user_id, category_id, content, created_at, updated_at FROM posts WHERE category_id = ? ORDER BY created_at DESC",
		categoryID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		var updatedAtStr sql.NullString

		err := rows.Scan(&post.PostID, &post.UserID, &post.CategoryID, &post.Content, &post.CreatedAt, &updatedAtStr)
		if err != nil {
			return nil, err
		}

		if updatedAtStr.Valid {
			updatedAt, err := time.Parse(time.RFC3339, updatedAtStr.String)
			if err == nil {
				post.UpdatedAt = &updatedAt
			}
		}

		posts = append(posts, post)
	}

	return posts, nil
}

func (r *PostRepository) GetAllPosts() ([]models.Post, error) {
	rows, err := r.DB.Query(
		"SELECT post_id, user_id, category_id, content, created_at, updated_at FROM posts ORDER BY created_at DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		var updatedAtStr sql.NullString

		err := rows.Scan(&post.PostID, &post.UserID, &post.CategoryID, &post.Content, &post.CreatedAt, &updatedAtStr)
		if err != nil {
			return nil, err
		}

		if updatedAtStr.Valid {
			updatedAt, err := time.Parse(time.RFC3339, updatedAtStr.String)
			if err == nil {
				post.UpdatedAt = &updatedAt
			}
		}

		posts = append(posts, post)
	}

	return posts, nil
}