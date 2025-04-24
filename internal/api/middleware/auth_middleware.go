package middleware

import (
	"context"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/services"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/utils"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

// Authentication middleware checks if the user is authenticated
type AuthMiddleware struct {
	AuthService *services.AuthService
}

// NewAuthMiddleware creates a new AuthMiddleware
func NewAuthMiddleware(authService *services.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		AuthService: authService,
	}
}

// Authenticate middleware verifies authentication and sets user in context
func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get the session cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			// No cookie means not authenticated - just continue
			next.ServeHTTP(w, r)
			return
		}

		// Validate the session
		session, err := m.AuthService.GetSessionByCookie(cookie.Value)
		if err != nil {
			// Session invalid or expired - clear the cookie
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
			})
			// Continue without authentication
			next.ServeHTTP(w, r)
			return
		}

		// Get the user
		user, err := m.AuthService.GetUserFromSession(session.UserID)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		// Set user in context
		ctx := context.WithValue(r.Context(), "user", user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth middleware ensures the user is authenticated
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value("user")
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, errors.ErrRequireAuth.Error())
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
