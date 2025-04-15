package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"platform.zone01.gr/git/ychaniot/forum/middleware"
	"platform.zone01.gr/git/ychaniot/forum/models"
	"platform.zone01.gr/git/ychaniot/forum/repository"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

// PostService handles post-related requests
type PostService struct {
	PostRepo     *repository.PostRepository
	CategoryRepo *repository.CategoryRepository
	CommentRepo  *repository.CommentRepository
}

// NewPostService creates a new PostService
func NewPostService(postRepo *repository.PostRepository, categoryRepo *repository.CategoryRepository, commentRepo *repository.CommentRepository) *PostService {
	return &PostService{
		PostRepo:     postRepo,
		CategoryRepo: categoryRepo,
		CommentRepo:  commentRepo,
	}
}

// GetAllPosts handles GET requests to /api/posts endpoint
func GetAllPosts(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// This handler is for the exact path /api/posts
		if r.URL.Path != "/api/posts" {
			utils.RespondWithError(w, http.StatusNotFound, "Not found")
			return
		}

		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get all posts
		posts, err := ps.PostRepo.GetAllPosts()
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve posts: "+err.Error())
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, posts)
	}
}

// GetPostByID handles requests to retrieve a single post by its ID
func GetPostByID(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract post ID from the URL
		postID := r.PathValue("id")
		if postID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Post ID is required")
			return
		}

		// Get the post from the repository
		post, err := ps.PostRepo.GetPostByID(postID)
		if err != nil {
			if err == sql.ErrNoRows {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
			} else {
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve post: "+err.Error())
			}
			return
		}

		// Get comments for this post
		comments, err := ps.CommentRepo.GetCommentsByPostID(postID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve comments: "+err.Error())
			return
		}

		// Build response with post and comments
		response := map[string]interface{}{
			"post":     post,
			"comments": comments,
		}

		// Get the current user if authenticated
		user := middleware.GetCurrentUser(r)
		if user != nil {
			// Check if the current user is the author
			response["is_author"] = (user.ID == post.UserID)
		}

		utils.RespondWithJSON(w, http.StatusOK, response)
	}
}

// CategoryPosts handles GET requests to /api/categories/{id}/posts endpoint
func CategoryPosts(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract category ID from the URL using PathValue
		categoryID := r.PathValue("id")
		if categoryID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Category ID is required")
			return
		}

		// Get category name to verify it exists
		categoryName, err := ps.CategoryRepo.GetCategoryName(categoryID)
		if err != nil {
			utils.RespondWithError(w, http.StatusNotFound, "Category not found")
			return
		}

		// Get posts for this category
		posts, err := ps.PostRepo.GetPostsByCategory(categoryID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve posts: "+err.Error())
			return
		}

		// Build response with category information
		response := map[string]interface{}{
			"category": models.Category{
				ID:   categoryID,
				Name: categoryName,
			},
			"posts": posts,
		}
		utils.RespondWithJSON(w, http.StatusOK, response)
	}
}

// PostCreate returns a handler for creating new posts
func PostCreate(postService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user (middleware already verified auth)
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Parse request body
		var postInput models.PostInput
		err := json.NewDecoder(r.Body).Decode(&postInput)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}

		// Validate request
		if postInput.CategoryID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Category ID is required")
			return
		}

		if postInput.Content == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Content is required")
			return
		}

		// Create post
		postCreate := models.PostCreate{
			UserID:     user.ID,
			CategoryID: postInput.CategoryID,
			Content:    postInput.Content,
		}

		post, err := postService.PostRepo.Create(postCreate)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create post: "+err.Error())
			return
		}

		// Return response
		utils.RespondWithJSON(w, http.StatusCreated, post)
	}
}

// PostUpdate returns a handler for updating existing posts
func PostUpdate(postService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow PUT requests
		if r.Method != http.MethodPut {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user (middleware already verified auth)
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Extract post ID from the URL
		postID := strings.TrimPrefix(r.URL.Path, "/api/posts/update/")

		// Validate post ID format
		if postID == "" || strings.Contains(postID, "/") {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		// Parse request body
		var postInput struct {
			Content string `json:"content"`
		}

		err := json.NewDecoder(r.Body).Decode(&postInput)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}

		// Validate request
		if postInput.Content == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Content is required")
			return
		}

		// Update post
		updatedPost, err := postService.PostRepo.Update(postID, user.ID, postInput.Content)
		if err != nil {
			if strings.Contains(err.Error(), "not found or not owned") {
				utils.RespondWithError(w, http.StatusForbidden, "Post not found or you don't have permission to update it")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to update post: "+err.Error())
			return
		}

		// Return response
		utils.RespondWithJSON(w, http.StatusOK, updatedPost)
	}
}

// PostDelete returns a handler for deleting existing posts
func PostDelete(postService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow DELETE requests
		if r.Method != http.MethodDelete {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user (middleware already verified auth)
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Extract post ID from the URL
		postID := strings.TrimPrefix(r.URL.Path, "/api/posts/delete/")

		// Validate post ID format
		if postID == "" || strings.Contains(postID, "/") {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		// Delete the post
		err := postService.PostRepo.Delete(postID, user.ID)
		if err != nil {
			if strings.Contains(err.Error(), "not found or not owned") {
				utils.RespondWithError(w, http.StatusForbidden, "Post not found or you don't have permission to delete it")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delete post: "+err.Error())
			return
		}

		// Return success response
		utils.RespondWithJSON(w, http.StatusOK, map[string]string{
			"message": "Post deleted successfully",
		})
	}
}
