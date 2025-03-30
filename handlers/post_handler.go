// handlers/post_handlers.go
package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"forum/models"
	"forum/repository"
)

type PostHandler struct {
	PostRepo *repository.PostRepository
}

func NewPostHandler(postRepo *repository.PostRepository) *PostHandler {
	return &PostHandler{PostRepo: postRepo}
}

func (h *PostHandler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
    // Only allow POST method
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    // Get user from context (this assumes auth middleware has set it)
    user, ok := r.Context().Value("user").(models.User) // Change to your actual User type
    if !ok {
        http.Error(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // Use the user ID from the user object
    userID := user.ID // Adjust field name to match your User struct

    // Decode request body
    var input models.PostInput
    err := json.NewDecoder(r.Body).Decode(&input)
    if err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    // Validate input
    if input.Content == "" {
        http.Error(w, "Content is required", http.StatusBadRequest)
        return
    }

    if input.CategoryID == "" {
        http.Error(w, "Category is required", http.StatusBadRequest)
        return
    }

    // Create post
    post, err := h.PostRepo.CreatePost(userID, input)
    if err != nil {
        http.Error(w, "Failed to create post: "+err.Error(), http.StatusInternalServerError)
        return
    }

    // Return success response
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) GetPostsHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get all posts
	posts, err := h.PostRepo.GetAllPosts()
	if err != nil {
		http.Error(w, "Failed to fetch posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) GetPostsByCategoryHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract category ID from path
	categoryID := strings.TrimPrefix(r.URL.Path, "/api/posts/category/")
	if categoryID == "" {
		http.Error(w, "Category ID is required", http.StatusBadRequest)
		return
	}

	// Get posts by category
	posts, err := h.PostRepo.GetPostsByCategory(categoryID)
	if err != nil {
		http.Error(w, "Failed to fetch posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) GetPostsByUserHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract user ID from path
	userID := strings.TrimPrefix(r.URL.Path, "/api/posts/user/")
	if userID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return
	}

	// Get posts by user
	posts, err := h.PostRepo.GetPostsByUserID(userID)
	if err != nil {
		http.Error(w, "Failed to fetch posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func (h *PostHandler) GetPostByIDHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract post ID from path
	postID := strings.TrimPrefix(r.URL.Path, "/api/posts/")
	if postID == "" || postID == "all" || strings.HasPrefix(postID, "category/") || strings.HasPrefix(postID, "user/") {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Get post
	post, err := h.PostRepo.GetPostByID(postID)
	if err != nil {
		http.Error(w, "Failed to fetch post: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}