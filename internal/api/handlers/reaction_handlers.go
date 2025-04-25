// handlers/reaction_handlers.go
package handlers

import (
	"net/http"
	"strconv"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/middleware"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/services"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/utils"
)

// HandlePostReaction manages reactions to posts (add/remove/toggle)
func HandlePostReaction(ReactionService *services.ReactionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Get parameters from URL
		postID := r.PathValue("post_id")
		reactionTypeStr := r.PathValue("reaction_type")

		// Validate post ID
		if postID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, errors.ErrPostIDRequired.Error())
			return
		}

		// Validate and convert reaction type
		reactionType, err := strconv.Atoi(reactionTypeStr)
		if err != nil || (reactionType != 1 && reactionType != 2) {
			utils.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidReactionType.Error())
			return
		}

		// Get current user
		user := middleware.GetCurrentUser(r)

		// Toggle the reaction
		err = ReactionService.TogglePostReaction(user.ID, postID, reactionType)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the result
		utils.RespondWithSuccess(w, http.StatusOK, nil)
	}
}

// HandleCommentReaction manages reactions to comments (add/remove/toggle)
func HandleCommentReaction(ReactionService *services.ReactionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Get parameters from URL
		commentID := r.PathValue("comment_id")
		reactionTypeStr := r.PathValue("reaction_type")

		// Validate comment ID
		if commentID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, errors.ErrCommentIDRequired.Error())
			return
		}

		// Validate and convert reaction type
		reactionType, err := strconv.Atoi(reactionTypeStr)
		if err != nil || (reactionType != 1 && reactionType != 2) {
			utils.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidReactionType.Error())
			return
		}

		// Get current user
		user := middleware.GetCurrentUser(r)

		// Toggle the reaction
		err = ReactionService.ToggleCommentReaction(user.ID, commentID, reactionType)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Respond with the result
		utils.RespondWithSuccess(w, http.StatusOK, nil)
	}
}
