package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/web/client"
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
			// No cookie means not authenticated, continue without user in context
			next.ServeHTTP(w, r)
			return
		}

		// Send request to API endpoint to validate session
		resp, err := am.AuthClient.Client.MakeRequest("POST", "/auth/user", nil, []*http.Cookie{cookieSession})
		if err != nil || !resp.Success {
			// Session invalid or expired - clear the cookie
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
			})
			// Continue without user in context
			next.ServeHTTP(w, r)
			return
		}

		// Extract user data from response
		var user models.User
		respData, err := json.Marshal(resp.Data)
		if err == nil {
			json.Unmarshal(respData, &user)
			// Set user in context
			ctx := context.WithValue(r.Context(), "user", &user)
			next.ServeHTTP(w, r.WithContext(ctx))
		} else {
			// Could not parse user data continue without user
			next.ServeHTTP(w, r)
		}
	})
}

// RequireAuth middleware ensures the user is authenticated
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value("user")
		if user == nil {
			http.Error(w, "You must be logged in to access this page", http.StatusUnauthorized)
			//handlers.RenderErrorTemplate(w, http.StatusUnauthorized, "You must be logged in to access this page")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GetCurrentUser returns the authenticated user from the context
func GetCurrentUser(r *http.Request) *models.User {
	userValue := r.Context().Value("user")

	if userValue == nil {
		return nil
	}

	user, ok := userValue.(*models.User)
	if !ok {
		return nil
	}

	return user
}
