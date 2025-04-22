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
		// Get the session cookie
		cookieSession, err := r.Cookie("session_id")
		if err != nil || cookieSession == nil {
			// No cookie means not authenticated, pass to next handler with "isLogged" flag as false
			r = r.WithContext(context.WithValue(r.Context(), "isLogged", false))
			next.ServeHTTP(w, r)
			return
		}

		// Send request to API endpoint to validate session
		resp, err := am.AuthClient.Client.MakeRequest("POST", "/auth/user", nil, []*http.Cookie{cookieSession})
		if err != nil || !resp.Success {
			// API returned an error or unsuccessful response, set "isLogged" to false
			r = r.WithContext(context.WithValue(r.Context(), "isLogged", false))
		} else {
			// Session validated, user is logged in, set "isLogged" to true
			r = r.WithContext(context.WithValue(r.Context(), "isLogged", true))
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

		// Call the next handler
		next(w, r)
	}
}
