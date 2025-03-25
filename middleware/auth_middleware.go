package middleware

import (
	"context"
	"net/http"
	"strings"

	"forum/config"
	"forum/models"
	"forum/repository"
	"forum/utils"
)

// Authentication middleware checks if the user is authenticated
type AuthMiddleware struct {
	SessionRepo *repository.SessionRepository
	UserRepo    *repository.UserRepository
}

// NewAuthMiddleware creates a new AuthMiddleware
func NewAuthMiddleware(sessionRepo *repository.SessionRepository, userRepo *repository.UserRepository) *AuthMiddleware {
	return &AuthMiddleware{
		SessionRepo: sessionRepo,
		UserRepo:    userRepo,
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
		session, err := m.SessionRepo.GetBySessionID(cookie.Value)
		if err != nil {
			// Session invalid or expired - just continue without authentication
			next.ServeHTTP(w, r)
			return
		}

		// Get the user
		user, err := m.UserRepo.GetByID(session.UserID)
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
			// if it's a request to api respond with json
			if strings.HasPrefix(r.URL.Path, "/api/") {
				utils.RespondWithError(w, http.StatusUnauthorized, config.ErrRequireAuth.Error())
				return
			} else {
				// For web request, we return an error to the Writer
				// we will posibly need to redirect to login/register page
				http.Error(w, "Authentication required", http.StatusUnauthorized)
				return
			}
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
