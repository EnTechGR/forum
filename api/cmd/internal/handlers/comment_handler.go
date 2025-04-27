package handlers

import (
	"encoding/json"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/middleware"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/services"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/utils"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

// CreateComment handles the creation of a new comment
func CreateComment(CommentService *services.CommentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Get post ID from path
		postID := r.PathValue("post_id")

		// Parse the request body
		req := models.CreateCommentRequest{}
		// Decode the JSON request body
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

		// Get user from context
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, errors.ErrRequireAuth.Error())
			return
		}

		// Create the comment
		comment, err := CommentService.CreateComment(user.ID, user.Username, postID, req.Content)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the created comment
		utils.RespondWithSuccess(w, http.StatusCreated, comment)
	}
}
