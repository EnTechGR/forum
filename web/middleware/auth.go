package middleware

import (
	"io"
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

// AuthRequest sends a request to API endpoints that require authentication.
// It copies the session cookie from the original request to the new request.
// It returns the response from the API or an error if the request fails.
func AuthRequest(method, url string, body io.Reader, r *http.Request) (*http.Response, error) {
	// Create a new request
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	// Set content type if body is not nil
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Copy the session cookie from the original request
	sessionCookie, err := r.Cookie("session_id")
	if err == nil {
		req.AddCookie(sessionCookie)
	}

	// Send the request
	client := &http.Client{}
	return client.Do(req)
}
