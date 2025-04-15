package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"platform.zone01.gr/git/ychaniot/forum/middleware"
	"platform.zone01.gr/git/ychaniot/forum/repository"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

// CommentService handles comment-related requests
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

// GetPostComments handles GET requests to retrieve comments for a post
func GetPostComments(cs *CommentService) http.HandlerFunc {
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

		// Get comments for this post
		comments, err := cs.CommentRepo.GetCommentsByPostID(postID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve comments: "+err.Error())
			return
		}

		utils.RespondWithJSON(w, http.StatusOK, comments)
	}
}

// CreateComment handles POST requests to add a comment to a post
func CreateComment(cs *CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST method
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user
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
		var commentInput struct {
			Content string `json:"content"`
		}
		err := json.NewDecoder(r.Body).Decode(&commentInput)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}

		// Validate request
		if commentInput.Content == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Content is required")
			return
		}

		// Create comment
		comment, err := cs.CommentRepo.Create(user.ID, user.Username, postID, commentInput.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create comment: "+err.Error())
			return
		}

		utils.RespondWithJSON(w, http.StatusCreated, comment)
	}
}

// UpdateComment handles PUT requests to update a comment
func UpdateComment(cs *CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow PUT method
		if r.Method != http.MethodPut {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Extract comment ID from the URL
		commentID := r.PathValue("id")
		if commentID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Comment ID is required")
			return
		}

		// Parse request body
		var commentInput struct {
			Content string `json:"content"`
		}
		err := json.NewDecoder(r.Body).Decode(&commentInput)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}

		// Validate request
		if commentInput.Content == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Content is required")
			return
		}

		// Update comment
		updatedComment, err := cs.CommentRepo.Update(commentID, user.ID, commentInput.Content)
		if err != nil {
			if strings.Contains(err.Error(), "not found or not owned") {
				utils.RespondWithError(w, http.StatusForbidden, "Comment not found or you don't have permission to update it")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to update comment: "+err.Error())
			return
		}

		utils.RespondWithJSON(w, http.StatusOK, updatedComment)
	}
}

// DeleteComment handles DELETE requests to remove a comment
func DeleteComment(cs *CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow DELETE method
		if r.Method != http.MethodDelete {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the authenticated user
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Extract comment ID from the URL
		commentID := r.PathValue("id")
		if commentID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Comment ID is required")
			return
		}

		// Delete the comment
		err := cs.CommentRepo.Delete(commentID, user.ID)
		if err != nil {
			if strings.Contains(err.Error(), "not found or not owned") {
				utils.RespondWithError(w, http.StatusForbidden, "Comment not found or you don't have permission to delete it")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delete comment: "+err.Error())
			return
		}

		// Return success response
		utils.RespondWithJSON(w, http.StatusOK, map[string]string{
			"message": "Comment deleted successfully",
		})
	}
}
