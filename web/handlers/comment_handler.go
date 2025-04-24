package handlers

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/web/client"
)

func CreateComment(commentClient *client.CommentClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			RenderErrorTemplate(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get post ID from URL
		postID := r.PathValue("post_id")

		// Parse form data
		if err := r.ParseForm(); err != nil {
			RenderErrorTemplate(w, http.StatusBadRequest, "Invalid form data")
			return
		}

		content := r.FormValue("content")
		csrfToken := r.FormValue("csrf_token") // Get CSRF token from form

		// Create comment request
		commentReq := models.CreateCommentRequest{
			Content: content,
		}

		// Get session cookie for authentication (if present)
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			RenderErrorTemplate(w, http.StatusUnauthorized, "Session expired")
			return
		}

		// Make API request to create comment with CSRF token
		err = commentClient.CreateComment(commentReq.Content, postID, sessionCookie, csrfToken)
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to create comment: "+err.Error())
			return
		}

		http.Redirect(w, r, "/posts/"+postID, http.StatusSeeOther)
	}
}
