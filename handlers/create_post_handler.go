package handlers

import (
	"encoding/json"
	"forum/middleware"
	"forum/models"
	"forum/repository"
	"forum/utils"
	"net/http"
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

func CreatePost(PostService *PostService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse the request body
		var req models.CreatePostRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		// Validate the post content
		if len(req.Content) == 0 {
			utils.RespondWithError(w, http.StatusBadRequest, "Post content cannot be empty")
			return
		}

		// Get user
		user := middleware.GetCurrentUser(r)
		// Get category ID
		categoryID, err := PostService.CategoryRepo.GetIDByName(req.CategoryName)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid category ID")
			return
		}

		post, err := PostService.PostRepo.Create(user.ID, categoryID, req.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the created post
		utils.RespondWithSuccess(w, http.StatusCreated, post)
	}
}
