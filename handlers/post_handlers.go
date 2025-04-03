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

// GetPostByID handles retrieving a specific post by ID
func GetPostByID(postService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract post ID from the URL
		postID := strings.TrimPrefix(r.URL.Path, "/api/posts/")

		// Validate post ID format
		if postID == "" || strings.Contains(postID, "/") {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		// Get the post by ID
		post, err := postService.PostRepo.GetPostByID(postID)
		if err != nil {
			if err.Error() == "post not found" {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve post: "+err.Error())
			return
		}

		// Return the post data
		utils.RespondWithJSON(w, http.StatusOK, post)
	}
}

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

		// Parse request body
		var postInput struct {
			CategoryID string `json:"category_id"`
			Content    string `json:"content"`
		}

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

		// Extract post ID from the URL - Updated for new path format
		path := strings.TrimPrefix(r.URL.Path, "/api/posts/update/")

		// Validate post ID format
		if path == "" || strings.Contains(path, "/") {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		postID := path // Now path contains just the post ID

		// Rest of your code remains the same...

		// Check if post exists and belongs to the user
		existingPost, err := postService.PostRepo.GetPostByID(postID)
		if err != nil {
			if err.Error() == "post not found" {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve post: "+err.Error())
			return
		}

		// Verify ownership
		if existingPost.UserID != user.ID {
			utils.RespondWithError(w, http.StatusForbidden, "You don't have permission to update this post")
			return
		}

		// Parse request body
		var postInput struct {
			Content string `json:"content"`
		}

		err = json.NewDecoder(r.Body).Decode(&postInput)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}

		// Validate request
		if postInput.Content == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Content is required")
			return
		}

		// Update post using the repository's Update method
		updatedPost, err := postService.PostRepo.Update(postID, user.ID, postInput.Content)
		if err != nil {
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

		// Extract post ID from the URL
		postID := strings.TrimPrefix(r.URL.Path, "/api/posts/delete/")

		// Validate post ID format
		if postID == "" || strings.Contains(postID, "/") {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}

		// Check if post exists and belongs to the user
		existingPost, err := postService.PostRepo.GetPostByID(postID)
		if err != nil {
			if err.Error() == "post not found" {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve post: "+err.Error())
			return
		}

		// Verify ownership
		if existingPost.UserID != user.ID {
			utils.RespondWithError(w, http.StatusForbidden, "You don't have permission to delete this post")
			return
		}

		// Delete the post (assume DeletePost method exists)
		err = postService.PostRepo.Delete(postID, user.ID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delete post: "+err.Error())
			return
		}

		// Return success response
		utils.RespondWithJSON(w, http.StatusOK, map[string]string{
			"message": "Post deleted successfully",
		})
	}
}
