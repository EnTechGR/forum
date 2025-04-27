package handlers

import (
	"net/http"
	"strconv"

	"platform.zone01.gr/git/ychaniot/forum/internal/web/client"
)

// PostReactionHandler handles reactions to posts (add/remove/toggle)
func PostReactionHandler(ReactionClient *client.ReactionClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			RenderErrorTemplate(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the referrer URL for redirecting back
		referer := r.Header.Get("Referer")
		if referer == "" {
			referer = "/"
		}

		// Get parameters from URL
		postID := r.PathValue("post_id")
		reactionTypeStr := r.PathValue("reaction_type")

		// Validate post ID
		if postID == "" {
			RenderErrorTemplate(w, http.StatusBadRequest, "Post ID is required")
			return
		}

		// Validate and convert reaction type
		reactionType, err := strconv.Atoi(reactionTypeStr)
		if err != nil || (reactionType != 1 && reactionType != 2) {
			RenderErrorTemplate(w, http.StatusBadRequest, "Invalid reaction type")
			return
		}

		// Get session cookie
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Toggle the reaction
		err = ReactionClient.PostReaction(postID, reactionTypeStr, sessionCookie)
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Redirect back to the referring page
		http.Redirect(w, r, referer, http.StatusSeeOther)
	}
}

// CommentReactionHandler handles reactions to comments (add/remove/toggle)
func CommentReactionHandler(ReactionClient *client.ReactionClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			RenderErrorTemplate(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the referrer URL for redirecting back
		referer := r.Header.Get("Referer")
		if referer == "" {
			referer = "/"
		}

		// Get parameters from URL
		commentID := r.PathValue("comment_id")
		reactionTypeStr := r.PathValue("reaction_type")

		// Validate comment ID
		if commentID == "" {
			RenderErrorTemplate(w, http.StatusBadRequest, "Comment ID is required")
			return
		}

		// Validate and convert reaction type
		reactionType, err := strconv.Atoi(reactionTypeStr)
		if err != nil || (reactionType != 1 && reactionType != 2) {
			RenderErrorTemplate(w, http.StatusBadRequest, "Invalid reaction type")
			return
		}

		// Get session cookie
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Toggle the reaction
		err = ReactionClient.CommentReaction(commentID, reactionTypeStr, sessionCookie)
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Redirect back to the referring page
		http.Redirect(w, r, referer, http.StatusSeeOther)
	}
}
