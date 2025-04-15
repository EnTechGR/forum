package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"platform.zone01.gr/git/ychaniot/forum/config"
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
			if err.Error() == "sql: no rows in result set" {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
			} else {
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve post: "+err.Error())
			}
			return
		}

		// Get the current user if authenticated
		user := middleware.GetCurrentUser(r)
		var isAuthor bool
		if user != nil {
			// We'd need to get the post's user ID to compare
			// Since our PostResponse model doesn't include user_id, we might need to fetch it separately
			// For now, we'll skip this and handle it in a future implementation
			isAuthor = false
		}

		// Build response with post and authorship info
		response := map[string]interface{}{
			"post":      post,
			"is_author": isAuthor,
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

		// Get category details to verify it exists and to include in response
		category, err := ps.CategoryRepo.GetCategoryWithPostCount(categoryID)
		if err != nil {
			if err == config.ErrCategoryNotFound {
				utils.RespondWithError(w, http.StatusNotFound, "Category not found")
			} else {
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve category: "+err.Error())
			}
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
			"category": category,
			"posts":    posts,
		}
		utils.RespondWithJSON(w, http.StatusOK, response)
	}
}

// CreatePost returns a handler for creating new posts
func CreatePost(ps *PostService) http.HandlerFunc {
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
		if len(postInput.CategoryIDs) == 0 {
			utils.RespondWithError(w, http.StatusBadRequest, "At least one category is required")
			return
		}

		// Validate content
		err = utils.ValidateContent(postInput.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Verify that all categories exist
		err = ps.CategoryRepo.VerifyCategoryIDs(postInput.CategoryIDs)
		if err != nil {
			if err == config.ErrCategoryNotFound {
				utils.RespondWithError(w, http.StatusBadRequest, "One or more categories not found")
			} else {
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to verify categories: "+err.Error())
			}
			return
		}

		// Create post
		postCreate := models.PostCreate{
			UserID:      user.ID,
			CategoryIDs: postInput.CategoryIDs,
			Content:     postInput.Content,
		}

		post, err := ps.PostRepo.Create(postCreate)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create post: "+err.Error())
			return
		}

		// Return response
		utils.RespondWithJSON(w, http.StatusCreated, post)
	}
}

// UpdatePost returns a handler for updating existing posts
func UpdatePost(ps *PostService) http.HandlerFunc {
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
		postID := r.PathValue("id")
		if postID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Post ID is required")
			return
		}

		// Parse request body
		var postInput models.PostUpdateInput
		err := json.NewDecoder(r.Body).Decode(&postInput)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}

		// Validate content
		err = utils.ValidateContent(postInput.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Verify categories if provided
		if postInput.CategoryIDs != nil && len(postInput.CategoryIDs) > 0 {
			err = ps.CategoryRepo.VerifyCategoryIDs(postInput.CategoryIDs)
			if err != nil {
				if err == config.ErrCategoryNotFound {
					utils.RespondWithError(w, http.StatusBadRequest, "One or more categories not found")
				} else {
					utils.RespondWithError(w, http.StatusInternalServerError, "Failed to verify categories: "+err.Error())
				}
				return
			}
		}

		// Update post
		updatedPost, err := ps.PostRepo.Update(postID, user.ID, postInput.Content, postInput.CategoryIDs)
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

// DeletePost returns a handler for deleting existing posts
func DeletePost(ps *PostService) http.HandlerFunc {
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
		postID := r.PathValue("id")
		if postID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Post ID is required")
			return
		}

		// Delete the post
		err := ps.PostRepo.Delete(postID, user.ID)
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

// GetUserPosts returns posts created by the current user
func GetUserPosts(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user (middleware already verified auth)
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Get posts for this user
		posts, err := ps.PostRepo.GetPostsByUserID(user.ID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve posts: "+err.Error())
			return
		}

		// Return response
		utils.RespondWithJSON(w, http.StatusOK, posts)
	}
}

// GetLikedPosts returns posts liked by the current user
func GetLikedPosts(ps *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user (middleware already verified auth)
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Get liked posts for this user
		posts, err := ps.PostRepo.GetLikedPostsByUserID(user.ID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve liked posts: "+err.Error())
			return
		}

		// Return response
		utils.RespondWithJSON(w, http.StatusOK, posts)
	}
}
