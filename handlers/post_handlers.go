package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"forum/middleware"
	"forum/models"
	"forum/repository"
	"forum/utils"
)

// PostService handles post-related requests
type PostService struct {
	PostRepo     *repository.PostRepository
	CategoryRepo *repository.CategoryRepository
}

// NewPostService creates a new PostService
func NewPostService(postRepo *repository.PostRepository, categoryRepo *repository.CategoryRepository) *PostService {
	return &PostService{
		PostRepo:     postRepo,
		CategoryRepo: categoryRepo,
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
		posts, err := ps.PostRepo.GetAll()
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve posts: "+err.Error())
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, posts)
	}
}

// PostCRUD handles POST, PUT, DELETE requests for creating, updating, and deleting posts
// This is a combined handler for all authenticated post operations
func PostCRUD(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get current user from context
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Handle request based on method
		switch r.Method {
		case http.MethodPost:
			// Create new post
			handleCreatePost(ps, w, r, user)
		case http.MethodPut:
			// Update existing post
			handleUpdatePost(ps, w, r, user)
		case http.MethodDelete:
			// Delete existing post
			handleDeletePost(ps, w, r, user)
		default:
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	}
}

// handleCreatePost creates a new post
func handleCreatePost(ps *PostService, w http.ResponseWriter, r *http.Request, user *models.User) {
	// For create, the URL should be exactly "/api/posts/crud/"
	if r.URL.Path != "/api/posts/crud/" {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid URL for post creation")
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

	// Verify category exists
	_, err = ps.CategoryRepo.GetByID(postInput.CategoryID)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid category ID: "+err.Error())
		return
	}

	err = utils.ValidateContent(postInput.Content)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid content: "+err.Error())
		return
	}

	// Create post
	postCreate := models.PostCreate{
		UserID:     user.ID,
		CategoryID: postInput.CategoryID,
		Content:    postInput.Content,
	}

	post, err := ps.PostRepo.Create(postCreate)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create post: "+err.Error())
		return
	}

	// Return response
	utils.RespondWithJSON(w, http.StatusCreated, post)
}

// handleUpdatePost updates an existing post
func handleUpdatePost(ps *PostService, w http.ResponseWriter, r *http.Request, user *models.User) {
	// Extract post ID from the URL
	path := r.URL.Path
	if !strings.HasPrefix(path, "/api/posts/crud/") {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid URL format")
		return
	}

	postID := strings.TrimPrefix(path, "/api/posts/crud/")
	if postID == "" {
		utils.RespondWithError(w, http.StatusBadRequest, "Post ID is required")
		return
	}

	// Parse request body
	var updateInput struct {
		Content string `json:"content"`
	}

	err := json.NewDecoder(r.Body).Decode(&updateInput)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Validate request
	if updateInput.Content == "" {
		utils.RespondWithError(w, http.StatusBadRequest, "Content is required")
		return
	}

	// Update post
	post, err := ps.PostRepo.Update(postID, user.ID, updateInput.Content)
	if err != nil {
		if err.Error() == "post not found or not owned by user" {
			utils.RespondWithError(w, http.StatusForbidden, "Cannot update post: not found or not owned by you")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to update post: "+err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, post)
}

// handleDeletePost deletes an existing post
func handleDeletePost(ps *PostService, w http.ResponseWriter, r *http.Request, user *models.User) {
	// Extract post ID from the URL
	path := r.URL.Path
	if !strings.HasPrefix(path, "/api/posts/crud/") {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid URL format")
		return
	}

	postID := strings.TrimPrefix(path, "/api/posts/crud/")
	if postID == "" {
		utils.RespondWithError(w, http.StatusBadRequest, "Post ID is required")
		return
	}

	// Delete post
	err := ps.PostRepo.Delete(postID, user.ID)
	if err != nil {
		if err.Error() == "post not found or not owned by user" {
			utils.RespondWithError(w, http.StatusForbidden, "Cannot delete post: not found or not owned by you")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delete post: "+err.Error())
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Post deleted successfully",
	})
}

// GetPostByID handles GET requests to /api/posts/get/{id} endpoint
func GetPostByID(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract post ID from the URL
		path := r.URL.Path
		if !strings.HasPrefix(path, "/api/posts/get/") {
			utils.RespondWithError(w, http.StatusNotFound, "Invalid URL format")
			return
		}

		postID := strings.TrimPrefix(path, "/api/posts/get/")

		// Validate post ID format
		if postID == "" || strings.Contains(postID, "/") {
			utils.RespondWithError(w, http.StatusNotFound, "Invalid post ID")
			return
		}

		// Get the post
		post, err := ps.PostRepo.GetPostByID(postID)
		if err != nil {
			if err.Error() == "post not found" {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve post: "+err.Error())
			return
		}

		utils.RespondWithJSON(w, http.StatusOK, post)
	}
}

// CategoryPosts handles requests to /api/categories/{id}/posts endpoint
func CategoryPosts(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract category ID from the URL
		path := strings.TrimPrefix(r.URL.Path, "/api/categories/")
		parts := strings.Split(path, "/")

		if len(parts) != 2 || parts[1] != "posts" {
			utils.RespondWithError(w, http.StatusNotFound, "Invalid category posts endpoint")
			return
		}

		categoryID := parts[0]

		// Validate category ID exists
		category, err := ps.CategoryRepo.GetByID(categoryID)
		if err != nil {
			if err.Error() == "category not found" {
				utils.RespondWithError(w, http.StatusNotFound, "Category not found")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve category: "+err.Error())
			return
		}

		// Get posts for this category
		posts, err := ps.CategoryRepo.GetPostsByCategory(categoryID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve posts: "+err.Error())
			return
		}

		// Build response with category information
		response := map[string]interface{}{
			"category": category,
			"posts":    posts,
		}

		utils.RespondWithJSON(w, http.StatusOK, response)
	}
}

// UserPosts handles requests to /api/users/{id}/posts endpoint
func UserPosts(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Check if the path follows the expected pattern
		if !strings.HasPrefix(r.URL.Path, "/api/users/") || !strings.HasSuffix(r.URL.Path, "/posts") {
			utils.RespondWithError(w, http.StatusNotFound, "Not found")
			return
		}

		// Extract user ID from the URL
		userID := strings.TrimPrefix(r.URL.Path, "/api/users/")
		userID = strings.TrimSuffix(userID, "/posts")

		// Handle special case for "me" endpoint (current user's posts)
		if userID == "me" {
			user := middleware.GetCurrentUser(r)
			if user == nil {
				utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
				return
			}
			userID = user.ID
		}

		// Get posts for this user
		posts, err := ps.PostRepo.GetPostsByUser(userID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve posts: "+err.Error())
			return
		}

		utils.RespondWithJSON(w, http.StatusOK, posts)
	}
}

// LikedPosts handles requests to /api/users/me/liked endpoint
func LikedPosts(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Check if the path is correct
		if r.URL.Path != "/api/users/me/liked" {
			utils.RespondWithError(w, http.StatusNotFound, "Not found")
			return
		}

		// Check if user is authenticated
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Get liked posts for this user
		posts, err := ps.PostRepo.GetLikedPostsByUser(user.ID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve liked posts: "+err.Error())
			return
		}

		utils.RespondWithJSON(w, http.StatusOK, posts)
	}
}
