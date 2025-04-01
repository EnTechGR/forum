package handlers

import (
	"encoding/json"
	"forum/config"
	"forum/middleware"
	"forum/models"
	"forum/repository"
	"forum/utils"
	"net/http"
)

type CommentService struct {
	CommentRepo *repository.CommentRepository
	PostRepo    *repository.PostRepository
}

// NewCommentService creates a new CommentService
func NewCommentService(commentRepo *repository.CommentRepository, postRepo *repository.PostRepository) *CommentService {
	return &CommentService{
		CommentRepo: commentRepo,
		PostRepo:    postRepo,
	}
}

// CreateComment handles the creation of a new comment
func CreateComment(CommentService *CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, config.ErrNotAllowed.Error())
			return
		}

		// Get post ID from path
		postID := r.PathValue("id")

		// Parse the request body
		req := models.CreateCommentRequest{}
		// Decode the JSON request body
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

		// Get user from context
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, config.ErrRequireAuth.Error())
			return
		}

		// Create the comment
		comment, err := CommentService.CommentRepo.Create(user.ID, user.Username, postID, req.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the created comment
		utils.RespondWithSuccess(w, http.StatusCreated, comment)
	}
}
