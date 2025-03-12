package middleware

import (
	"context"
	"log"
	"net/http"

	"forum/models"
)

// Authentication middleware checks if the user is authenticated
type AuthMiddleware struct {
	SessionRepo *models.SessionRepository
	UserRepo    *models.UserRepository
}

// NewAuthMiddleware creates a new AuthMiddleware
func NewAuthMiddleware(sessionRepo *models.SessionRepository, userRepo *models.UserRepository) *AuthMiddleware {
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
			// No cookie, proceed as unauthenticated
			next.ServeHTTP(w, r)
			return
		}
		// debugging
		log.Printf("Found session_id cookie: %s", cookie.Value)

		// Validate the session
		session, err := m.SessionRepo.GetBySessionID(cookie.Value)
		if err != nil {
			// debugging
			log.Printf("Session validation failed: %v", err)
			// Invalid or expired session, clear the cookie and continue as unauthenticated
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
			})
			next.ServeHTTP(w, r)
			return
		}

		// debugging
		log.Printf("Session validated for user: %s", session.UserID)

		// Get the user
		user, err := m.UserRepo.GetByID(session.UserID)
		if err != nil {
			// User not found, clear the cookie and continue as unauthenticated
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
			})
			next.ServeHTTP(w, r)
			return
		}

		// debugging
		log.Printf("User retrieved: %+v", user)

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
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GetCurrentUser returns the authenticated user from the context
func GetCurrentUser(r *http.Request) *models.User {
	userValue := r.Context().Value("user")
	//debugging
	log.Printf("Context user value: %+v", userValue)

	user, ok := userValue.(*models.User)
	if !ok {
		// debugging
		log.Printf("Failed to convert user value to *models.User")
		return nil
	}
	return user
}
