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

		// Get CSRF token from context
		var csrfToken string
		if tokenVal := r.Context().Value("CSRFToken"); tokenVal != nil {
			csrfToken = tokenVal.(string)
		}

		// Get posts from API using the client with CSRF token
		posts, err := postClient.GetUserPosts(sessionCookie, csrfToken)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := struct {
			Posts     []models.PostResponse
			ViewType  string
			CSRFToken string
		}{
			Posts:     posts,
			ViewType:  "posts", // Default view is "posts"
			CSRFToken: csrfToken,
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

		// Get CSRF token from form or context
		var csrfToken string
		if r.Method == http.MethodPost {
			csrfToken = r.FormValue("csrf_token")
		} else if tokenVal := r.Context().Value("CSRFToken"); tokenVal != nil {
			csrfToken = tokenVal.(string)
		}

		// Get posts from API using the client with CSRF token
		posts, err := postClient.GetUserPosts(sessionCookie, csrfToken)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := struct {
			Posts     []models.PostResponse
			ViewType  string
			CSRFToken string
		}{
			Posts:     posts,
			ViewType:  "posts",
			CSRFToken: csrfToken,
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

		// Get CSRF token from form or context
		var csrfToken string
		if r.Method == http.MethodPost {
			csrfToken = r.FormValue("csrf_token")
		} else if tokenVal := r.Context().Value("CSRFToken"); tokenVal != nil {
			csrfToken = tokenVal.(string)
		}

		// Get liked posts from API using the client with CSRF token
		likedPosts, err := postClient.GetUserLikedPosts(sessionCookie, csrfToken)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := struct {
			Posts     []models.PostResponse
			ViewType  string
			CSRFToken string
		}{
			Posts:     likedPosts,
			ViewType:  "liked",
			CSRFToken: csrfToken,
		}

		err = Templates.ExecuteTemplate(w, "profile.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
	}
}
