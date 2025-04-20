package handlers

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/web/client"
)

func ProfilePage(postClient *client.PostClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/profile" {
			RenderErrorTemplate(w, http.StatusNotFound, "Page not found")
			return
		}

		// Get cookie to check if user is logged in
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			RenderErrorTemplate(w, http.StatusUnauthorized, "You are not logged in")
			return
		}

		// Get posts from API using the client
		// Since we will show first the user's posts by default, we will pass the user's posts to the template
		posts, err := postClient.GetUserPosts(sessionCookie)
		if err != nil {
			http.Error(w, "apo do to pires", http.StatusInternalServerError)
			return
		}

		var data = struct {
			Posts    []models.PostResponse
			ViewType string
		}{
			Posts:    posts,
			ViewType: "posts", // Default view is "posts"
		}

		err = Templates.ExecuteTemplate(w, "profile.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
	}
}

// GetUserPosts retrieves the posts of the logged-in user
func GetUserPosts(postClient *client.PostClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get Cookie
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "You are not logged in", http.StatusUnauthorized)
			return
		}

		// Get posts from API using the client
		posts, err := postClient.GetUserPosts(sessionCookie)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var data = struct {
			Posts    []models.PostResponse
			ViewType string
		}{
			Posts:    posts,
			ViewType: "posts",
		}

		err = Templates.ExecuteTemplate(w, "profile.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
	}
}

// GetLikedPosts retrieves the posts liked by the logged-in user
func GetLikedPosts(postClient *client.PostClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get Cookie
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			http.Error(w, "You are not logged in", http.StatusUnauthorized)
			return
		}

		// Get liked posts from API using the client
		likedPosts, err := postClient.GetUserLikedPosts(sessionCookie)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var data = struct {
			Posts    []models.PostResponse
			ViewType string
		}{
			Posts:    likedPosts,
			ViewType: "liked",
		}

		err = Templates.ExecuteTemplate(w, "profile.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
	}
}
