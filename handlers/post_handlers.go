package handlers

import (
	"encoding/json"
	"forum/config"
	"forum/middleware"
	"forum/models"
	"forum/repository"
	"forum/utils"
	"net/http"
	"strings"
)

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

// CreatePost handles the creation of a new post
func CreatePost(PostService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, config.ErrNotAllowed.Error())
			return
		}

		// Parse the request body
		var req models.CreatePostRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, config.ErrInvalidRequest.Error())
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
		// Get category ID
		categoryID, err := PostService.CategoryRepo.GetCategoryID(req.CategoryName)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Create the post and return postResponse
		post, err := PostService.PostRepo.Create(user.ID, user.Username, categoryID, req.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the created post
		utils.RespondWithSuccess(w, http.StatusCreated, post)
	}
}

// GetAllPosts handles the retrieval of all posts
func GetAllPosts(PostService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, config.ErrNotAllowed.Error())
			return
		}

		posts, err := PostService.PostRepo.GetAllPosts()
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the posts
		utils.RespondWithSuccess(w, http.StatusOK, posts)
	}
}

// GetPostByID handles the retrieval of a post by its ID
func GetPostByID(PostService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, config.ErrNotAllowed.Error())
			return
		}

		// Extract ID from path
		path := strings.TrimPrefix(r.URL.Path, "/api/posts/")
		if path == "" || strings.Contains(path, "/") {
			utils.RespondWithError(w, http.StatusBadRequest, config.ErrInvalidRequest.Error())
			return
		}
		postID := path

		post, err := PostService.PostRepo.GetPostByID(postID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the post
		utils.RespondWithSuccess(w, http.StatusOK, post)
	}
}

// GetPostsByCategory handles the retrieval of posts by category
func GetPostsByCategory(PostService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, config.ErrNotAllowed.Error())
			return
		}

		// Extract category ID from path
		categoryID := strings.TrimPrefix(r.URL.Path, "/api/posts/category/")
		if categoryID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, config.ErrInvalidRequest.Error())
			return
		}

		posts, err := PostService.PostRepo.GetPostsByCategory(categoryID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the posts
		utils.RespondWithSuccess(w, http.StatusOK, posts)
	}
}
