package middleware

import (
	"net/http"
)

// RequireAuth is a middleware that checks if the user is authenticated by looking for a session cookie.
func RequireAuth(next func(http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if the user is authenticated
		sessionCookie, err := r.Cookie("session_id")
		if err != nil || sessionCookie == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Call the next handler
		next(w, r)
	}
}
