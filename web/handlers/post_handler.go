package handlers

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/web/client"
)

type SinglePostData struct {
	Post     models.SinglePostResponse
	IsLogged bool
}

func GetPost(postClient *client.PostClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			// Render post form
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get post ID from URL
		postID := r.PathValue("post_id")

		// Use client to fetch post
		post, err := postClient.GetPostByID(postID)
		if err != nil {
			http.Error(w, "Failed to fetch post: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Check if user is logged in
		// Get session cookie for authentication (if present)
		sessionCookie, _ := r.Cookie("session_id")
		isLogged := (sessionCookie != nil)

		data := SinglePostData{
			Post:     *post,
			IsLogged: isLogged,
		}

		// Render the post template with the post data
		err = Templates.ExecuteTemplate(w, "post.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
		}
	}
}
