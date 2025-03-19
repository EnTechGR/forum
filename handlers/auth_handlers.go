package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"strings"

	"forum/middleware"
	"forum/models"
	"forum/utils"
)

// UserService handles authentication-related requests
type UserService struct {
	UserRepo    *models.UserRepository
	SessionRepo *models.SessionRepository
}

// Userservice creates a new UserService
func NewUserService(userRepo *models.UserRepository, sessionRepo *models.SessionRepository) *UserService {
	return &UserService{
		UserRepo:    userRepo,
		SessionRepo: sessionRepo,
	}
}

// RegisterUser handles user registration
func RegisterUser(userService *UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse request body
		var reg models.UserRegistration
		err := json.NewDecoder(r.Body).Decode(&reg)
		if err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// validate username
		err = utils.ValidateUsername(reg.Username)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// validate email
		err = utils.ValidateEmail(reg.Email)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// validate password
		err = utils.ValidatePassword(reg.Password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Create user
		user, err := userService.UserRepo.Create(reg)
		if err != nil {
			switch err {
			case models.ErrEmailTaken:
				http.Error(w, "Email is already taken", http.StatusConflict)
			case models.ErrUsernameTaken:
				http.Error(w, "Username is already taken", http.StatusConflict)
			default:
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		// Return response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)
	}
}

// LoginUser handles user login
func LoginUser(userService *UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "", http.StatusMethodNotAllowed)
			return
		}

		// Parse request body
		var login models.UserLogin
		err := json.NewDecoder(r.Body).Decode(&login)
		if err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		// Validate request - basic required fields check
		if login.Email == "" || login.Password == "" {
			http.Error(w, "Email and password are required", http.StatusBadRequest)
			return
		}

		// Normalize email (convert to lowercase)
		login.Email = strings.ToLower(login.Email)

		// Basic email format validation
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(login.Email) {
			// Use generic error for security (don't reveal if email format is invalid)
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		user, err := userService.UserRepo.Authenticate(login)
		if err != nil {
			switch err {
			case models.ErrInvalidCredentials:
				http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			case models.ErrUserNotFound:
				http.Error(w, "User not found", http.StatusNotFound)
			default:
				log.Printf("Login error: %v", err)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		// Create a new session
		session, err := userService.SessionRepo.Create(user.ID, r.RemoteAddr)
		if err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		// Set the session cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    session.SessionID,
			Path:     "/",
			Expires:  session.ExpiresAt,
			HttpOnly: true,
			Secure:   r.TLS != nil, // Set Secure flag if TLS is enabled
			SameSite: http.SameSiteStrictMode,
		})

		// Return JSON response only
		w.Header().Set("Content-Type", "application/json")
		response := models.LoginResponse{
			User:      *user,
			SessionID: session.SessionID,
		}
		json.NewEncoder(w).Encode(response)
	}
}

// LogoutUser handles user logout
func LogoutUser(userService *UserService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// Only allow POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get current user from context (we know it exists because of RequireAuth middleware)
		user := middleware.GetCurrentUser(r)

		// Get the session cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			// If no cookie, nothing to do
			w.WriteHeader(http.StatusOK)
			return
		}

		// Delete the session
		err = userService.SessionRepo.Delete(cookie.Value)
		if err != nil {
			http.Error(w, "Failed to logout", http.StatusInternalServerError)
			return
		}

		// Clear the cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
		})

		log.Printf("User %s has logged out", user.ID)

		w.WriteHeader(http.StatusOK)
	}
}
