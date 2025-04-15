package handlers

import (
	"encoding/json"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/middleware"
	"platform.zone01.gr/git/ychaniot/forum/models"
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
			if err == config.ErrPostNotFound {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve comments: "+err.Error())
			return
		}

		utils.RespondWithJSON(w, http.StatusOK, comments)
	}
}

// GetCommentByID handles GET requests to retrieve a single comment
func GetCommentByID(cs *CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract comment ID from the URL
		commentID := r.PathValue("id")
		if commentID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Comment ID is required")
			return
		}

		// Get the comment
		comment, err := cs.CommentRepo.GetCommentByID(commentID)
		if err != nil {
			if err == config.ErrCommentNotFound {
				utils.RespondWithError(w, http.StatusNotFound, "Comment not found")
				return
			}
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve comment: "+err.Error())
			return
		}

		// Get current user to determine if they're the author
		user := middleware.GetCurrentUser(r)
		isAuthor := false
		if user != nil {
			isOwner, err := cs.CommentRepo.IsCommentOwner(commentID, user.ID)
			if err == nil {
				isAuthor = isOwner
			}
		}

		// Build response
		response := map[string]interface{}{
			"comment":   comment,
			"is_author": isAuthor,
		}

		utils.RespondWithJSON(w, http.StatusOK, response)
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
		var commentInput models.CommentInput
		err := json.NewDecoder(r.Body).Decode(&commentInput)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}

		// Validate content length
		err = utils.ValidateContent(commentInput.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Create comment
		comment, err := cs.CommentRepo.Create(user.ID, postID, commentInput.Content)
		if err != nil {
			if err == config.ErrPostNotFound {
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
				return
			}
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
		var commentInput models.CommentInput
		err := json.NewDecoder(r.Body).Decode(&commentInput)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
			return
		}

		// Validate content length
		err = utils.ValidateContent(commentInput.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Update comment
		comment, err := cs.CommentRepo.Update(commentID, user.ID, commentInput.Content)
		if err != nil {
			switch err {
			case config.ErrCommentNotFound:
				utils.RespondWithError(w, http.StatusNotFound, "Comment not found")
			case config.ErrCommentNotOwned:
				utils.RespondWithError(w, http.StatusForbidden, "You don't have permission to update this comment")
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to update comment: "+err.Error())
			}
			return
		}

		utils.RespondWithJSON(w, http.StatusOK, comment)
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
			switch err {
			case config.ErrCommentNotFound:
				utils.RespondWithError(w, http.StatusNotFound, "Comment not found")
			case config.ErrCommentNotOwned:
				utils.RespondWithError(w, http.StatusForbidden, "You don't have permission to delete this comment")
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delete comment: "+err.Error())
			}
			return
		}

		// Return success response
		utils.RespondWithJSON(w, http.StatusOK, map[string]string{
			"message": "Comment deleted successfully",
		})
	}
}
