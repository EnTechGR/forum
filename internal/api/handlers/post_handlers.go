package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/middleware"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/services"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/utils"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

// CreatePost handles the creation of a new post
func CreatePost(PostService *services.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Parse the request body
		var req models.CreatePostRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidRequest.Error())
			return
		}

		// Sanitize content
		req.Content, err = utils.SanitizeContent(req.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Get user
		user := middleware.GetCurrentUser(r)

		// Get category IDs for all category names
		var categoryIDs []string
		for _, categoryName := range req.CategoryNames {
			categoryID, err := PostService.GetCategoryIDByName(categoryName)
			if err != nil {
				utils.RespondWithError(w, http.StatusBadRequest, fmt.Sprintf("Invalid category: %s", categoryName))
				return
			}
			categoryIDs = append(categoryIDs, categoryID)
		}

		// Create the post with multiple categories
		postResponse, err := PostService.CreatePost(user.ID, user.Username, categoryIDs, req.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the created post
		utils.RespondWithSuccess(w, http.StatusCreated, postResponse)
	}
}

// GetAllPosts handles the retrieval of all posts
func GetAllPosts(PostService *services.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		posts, err := PostService.GetAllPosts()
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the posts
		utils.RespondWithSuccess(w, http.StatusOK, posts)
	}
}

// GetPostByID handles the retrieval of a post by its ID with all comments
func GetPostByID(PostService *services.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Get post ID from path parameter
		postID := r.PathValue("post_id")

		// Get the single post with comments
		singlePost, err := PostService.GetPostByID(postID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the complete post data
		utils.RespondWithSuccess(w, http.StatusOK, singlePost)
	}
}

// GetPostsByCategory handles the retrieval of posts by category
func GetPostsByCategory(PostService *services.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Get category ID from path
		categoryID := r.PathValue("category_id")

		// Get posts for this category
		posts, err := PostService.GetPostsByCategoryID(categoryID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the posts
		utils.RespondWithSuccess(w, http.StatusOK, posts)
	}
}

// GetPostsByUser handles the retrieval of posts by user
func GetUserPosts(PostService *services.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Get current user
		user := middleware.GetCurrentUser(r)

		// Get posts for this user
		posts, err := PostService.GetUserPosts(user.ID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the posts
		utils.RespondWithSuccess(w, http.StatusOK, posts)
	}
}

// GetUserLikedPosts handles the retrieval of posts liked by the user
func GetUserLikedPosts(PostService *services.PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Get current user
		user := middleware.GetCurrentUser(r)

		// Get liked posts for this user
		posts, err := PostService.GetUserLikedPosts(user.ID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the liked posts
		utils.RespondWithSuccess(w, http.StatusOK, posts)
	}
}
