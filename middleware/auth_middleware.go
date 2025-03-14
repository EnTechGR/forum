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
			next.ServeHTTP(w, r)
			return
		}

		// Check if session exists in database directly
		var count int
		err = m.SessionRepo.DB.QueryRow("SELECT COUNT(*) FROM sessions WHERE session_id = ?", cookie.Value).Scan(&count)
		if err != nil {
			log.Printf("Error checking session in DB: %v", err)
		} else {
			log.Printf("Session in database: %v (count=%d)", count > 0, count)
		}

		// Dump the session data directly from DB for debugging
		var userID, sessionID, ipAddr, createdAt, expiresAt string
		err = m.SessionRepo.DB.QueryRow("SELECT user_id, session_id, ip_address, created_at, expires_at FROM sessions WHERE session_id = ?",
			cookie.Value).Scan(&userID, &sessionID, &ipAddr, &createdAt, &expiresAt)
		if err != nil {
			log.Printf("Error fetching session data: %v", err)
		} else {
			log.Printf("Session data from DB - userID: %s, sessionID: %s, created: %s, expires: %s",
				userID, sessionID, createdAt, expiresAt)
		}

		// Validate the session
		session, err := m.SessionRepo.GetBySessionID(cookie.Value)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		// Get the user
		user, err := m.UserRepo.GetByID(session.UserID)
		if err != nil {
			log.Printf("Failed to get user: %v", err)
			next.ServeHTTP(w, r)
			return
		}

		log.Printf("User retrieved successfully: %+v", user)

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

	if userValue == nil {
		return nil
	}

	user, ok := userValue.(*models.User)
	if !ok {
		return nil
	}

	return user
}
