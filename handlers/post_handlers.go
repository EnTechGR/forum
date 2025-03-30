package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"forum/middleware"
	"forum/models"
	"forum/repository"
	"forum/utils"
)

// PostService handles post-related requests
type PostService struct {
	PostRepo *repository.PostRepository
}

// NewPostService creates a new PostService
func NewPostService(postRepo *repository.PostRepository) *PostService {
	return &PostService{
		PostRepo: postRepo,
	}
}

// GetAllPosts handles retrieving all posts with optional filtering
func GetAllPosts(postService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract filter parameters from query string
		filter := make(map[string]interface{})

		// Category filter
		categoryID := r.URL.Query().Get("category_id")
		if categoryID != "" {
			filter["category_id"] = categoryID
		}

		// Get posts
		posts, err := postService.PostRepo.GetAll(filter)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve posts: "+err.Error())
			return
		}

		// Return response
		w.Header().Set("Content-Type", "application/json")
		response := models.APIResponse{
			Success: true,
			Data:    posts,
		}
		json.NewEncoder(w).Encode(response)
	}
}

// CreatePost handles creating a new post with improved error handling
func CreatePost(postService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user (already checked by RequireAuth middleware)
		user := middleware.GetCurrentUser(r)
		if user == nil {
			// This shouldn't happen due to RequireAuth, but check as a safety measure
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		fmt.Printf("Creating post for user: %s (%s)\n", user.Username, user.ID)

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

		// Log the received input
		fmt.Printf("Post input - Category ID: %s, Content length: %d\n",
			postInput.CategoryID, len(postInput.Content))

		// Validate request
		if postInput.CategoryID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Category ID is required")
			return
		}

		if postInput.Content == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Content is required")
			return
		}

		// Check if category exists
		var categoryExists bool
		err = postService.PostRepo.DB.QueryRow("SELECT COUNT(*) > 0 FROM categories WHERE category_id = ?",
			postInput.CategoryID).Scan(&categoryExists)
		if err != nil {
			fmt.Printf("Error checking category existence: %v\n", err)
			utils.RespondWithError(w, http.StatusInternalServerError, "Error validating category")
			return
		}

		if !categoryExists {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid category ID: Category does not exist")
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
			fmt.Printf("Error creating post: %v\n", err)
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create post: "+err.Error())
			return
		}

		// Return response
		utils.RespondWithJSON(w, http.StatusCreated, post)
	}
}

// GetPostByID handles retrieving a specific post by its ID
func GetPostByID(postService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract the path and remove trailing slash if present
		path := strings.TrimSuffix(r.URL.Path, "/")
		
		// Extract the base path prefix
		basePath := "/api/posts/"
		if !strings.HasPrefix(path, basePath) {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid URL format")
			return
		}
		
		// Get the ID by removing the base path
		postID := strings.TrimPrefix(path, basePath)
		
		if postID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Post ID is required")
			return
		}

		// Get the post by ID
		post, err := postService.PostRepo.GetPostByID(postID)
		if err != nil {
			// Check if post was not found
			if strings.Contains(err.Error(), "post not found") {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
				return
			}
			// For other errors
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve post: "+err.Error())
			return
		}

		// Return the post data
		utils.RespondWithJSON(w, http.StatusOK, post)
	}
}