package handlers

import (
	"net/http"
	"strconv"

	"platform.zone01.gr/git/ychaniot/forum/web/client"
)

// PostReactionHandler handles reactions to posts (add/remove/toggle)
func PostReactionHandler(ReactionClient *client.ReactionClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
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

		// Get CSRF token from form
		csrfToken := r.FormValue("csrf_token")

		// Validate post ID
		if postID == "" {
			http.Error(w, "Post ID is required", http.StatusBadRequest)
			return
		}

		// Validate and convert reaction type
		reactionType, err := strconv.Atoi(reactionTypeStr)
		if err != nil || (reactionType != 1 && reactionType != 2) {
			http.Error(w, "Invalid reaction type", http.StatusBadRequest)
			return
		}

		// Get session cookie
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Toggle the reaction with CSRF token
		err = ReactionClient.PostReaction(postID, reactionTypeStr, sessionCookie, csrfToken)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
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
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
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

		// Get CSRF token from form
		csrfToken := r.FormValue("csrf_token")

		// Validate comment ID
		if commentID == "" {
			http.Error(w, "Comment ID is required", http.StatusBadRequest)
			return
		}

		// Validate and convert reaction type
		reactionType, err := strconv.Atoi(reactionTypeStr)
		if err != nil || (reactionType != 1 && reactionType != 2) {
			http.Error(w, "Invalid reaction type", http.StatusBadRequest)
			return
		}

		// Get session cookie
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Toggle the reaction with CSRF token
		err = ReactionClient.CommentReaction(commentID, reactionTypeStr, sessionCookie, csrfToken)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Redirect back to the referring page
		http.Redirect(w, r, referer, http.StatusSeeOther)
	}
}
