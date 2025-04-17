package middleware

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/web/handlers"
)

// RequireAuth is a middleware that checks if the user is authenticated by looking for a session cookie.
func RequireAuth(next func(http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if the user is authenticated
		sessionCookie, err := r.Cookie("session_id")
		if err != nil || sessionCookie == nil {
			handlers.RenderErrorTemplate(w, http.StatusUnauthorized, "You must be logged in to access this page.")
			return
		}

		// Call the next handler
		next(w, r)
	}
}
