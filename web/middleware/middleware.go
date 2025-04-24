package middleware

import (
	"context"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/web/client"
	"platform.zone01.gr/git/ychaniot/forum/web/handlers"
)

type AuthMiddleware struct {
	AuthClient *client.AuthClient
}

func NewAuthMiddleware(AuthClient *client.AuthClient) *AuthMiddleware {
	return &AuthMiddleware{
		AuthClient: AuthClient,
	}
}

// Authenticate middleware checks authentication and sets the user in the context
func (am *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get the CSRF token from cookie and add to context for templates
		csrfToken := am.AuthClient.GetCSRFToken(r)
		ctx := context.WithValue(r.Context(), "CSRFToken", csrfToken)
		r = r.WithContext(ctx)

		// Get the session cookie
		cookieSession, err := r.Cookie("session_id")
		if err != nil || cookieSession == nil {
			// No cookie means not authenticated, pass to next handler with "isLogged" flag as false
			ctx = context.WithValue(r.Context(), "isLogged", false)
			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
			return
		}

		// Create headers with CSRF token
		headers := map[string]string{}
		if csrfToken != "" {
			headers["X-CSRF-Token"] = csrfToken
		}

		// Send request to API endpoint to validate session
		resp, err := am.AuthClient.Client.MakeRequestWithHeaders(
			"POST",
			"/auth/user",
			nil,
			[]*http.Cookie{cookieSession},
			headers,
		)

		if err != nil || !resp.Success {
			// API returned an error or unsuccessful response, set "isLogged" to false
			ctx = context.WithValue(r.Context(), "isLogged", false)
			r = r.WithContext(ctx)
		} else {
			// Session validated, user is logged in, set "isLogged" to true
			ctx = context.WithValue(r.Context(), "isLogged", true)
			r = r.WithContext(ctx)
		}

		// Continue to the next handler
		next.ServeHTTP(w, r)
	})
}

// RequireAuth is a middleware that checks if the user is authenticated by looking for a session cookie.
func (am *AuthMiddleware) RequireAuth(next func(http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if the user is authenticated
		sessionCookie, err := r.Cookie("session_id")
		if err != nil || sessionCookie == nil {
			handlers.RenderErrorTemplate(w, http.StatusUnauthorized, "You must be logged in to access this page.")
			return
		}

		// Check for CSRF token cookie
		csrfCookie, err := r.Cookie("csrf_token")
		if err != nil || csrfCookie == nil {
			handlers.RenderErrorTemplate(w, http.StatusForbidden, "Invalid session. Please log in again.")
			return
		}

		// Add CSRF token to context for the next handler
		ctx := context.WithValue(r.Context(), "CSRFToken", csrfCookie.Value)
		r = r.WithContext(ctx)

		// Call the next handler
		next(w, r.WithContext(ctx))
	}
}

// CSRFMiddleware adds CSRF protection to routes
func (am *AuthMiddleware) CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip CSRF check for GET, HEAD, OPTIONS requests
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		// Also skip for login and register endpoints
		if r.URL.Path == "/login" || r.URL.Path == "/register" {
			next.ServeHTTP(w, r)
			return
		}

		// For state-changing methods, verify CSRF token
		csrfCookie, err := r.Cookie("csrf_token")
		if err != nil {
			handlers.RenderErrorTemplate(w, http.StatusForbidden, "CSRF validation failed: missing token.")
			return
		}

		// Get token from form or header
		formToken := r.FormValue("csrf_token")
		headerToken := r.Header.Get("X-CSRF-Token")

		// Check if either token matches the cookie
		if formToken != csrfCookie.Value && headerToken != csrfCookie.Value {
			handlers.RenderErrorTemplate(w, http.StatusForbidden, "CSRF validation failed: invalid token.")
			return
		}

		// Continue to the next handler
		next.ServeHTTP(w, r)
	})
}
