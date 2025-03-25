package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"forum/config"
	"forum/models"
	"forum/repository"
	"forum/utils"
)

// AuthService handles authentication-related requests
type AuthService struct {
	UserRepo    *repository.UserRepository
	SessionRepo *repository.SessionRepository
}

// AuthService creates a new AuthService
func NewAuthService(userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository) *AuthService {
	return &AuthService{
		UserRepo:    userRepo,
		SessionRepo: sessionRepo,
	}
}

// RegisterUser handles user registration
func RegisterUser(AuthService *AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Parse request body
		var reg models.UserRegistration
		err := json.NewDecoder(r.Body).Decode(&reg)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// validate username
		err = utils.ValidateUsername(reg.Username)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid username")
			return
		}

		// validate email
		err = utils.ValidateEmail(reg.Email)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid email")
			return
		}

		// validate password
		err = utils.ValidatePassword(reg.Password)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid password")
			return
		}

		// Create user
		user, err := AuthService.UserRepo.Create(reg)
		if err != nil {
			switch err {
			case config.ErrEmailTaken:
				utils.RespondWithError(w, http.StatusConflict, "Email is already taken")
			case config.ErrUsernameTaken:
				utils.RespondWithError(w, http.StatusConflict, "Username is already taken")
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create user")
			}
			return
		}

		// Return success response
		utils.RespondWithSuccess(w, http.StatusCreated, user)
	}
}

// LoginUser handles user login
func LoginUser(AuthService *AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Parse request body
		var login models.UserLogin
		err := json.NewDecoder(r.Body).Decode(&login)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate request - basic required fields check
		if login.Email == "" || login.Password == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Missing required fields")
			return
		}

		// Normalize email (convert to lowercase)
		login.Email = strings.ToLower(login.Email)

		// Basic email format validation
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(login.Email) {
			utils.RespondWithError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		user, err := AuthService.UserRepo.Authenticate(login)
		if err != nil {
			switch err {
			case config.ErrInvalidCredentials, config.ErrUserNotFound:
				utils.RespondWithError(w, http.StatusUnauthorized, "Invalid credentials")
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, "Authentication failed")
			}
			return
		}

		// Create a new session
		session, err := AuthService.SessionRepo.Create(user.ID, r.RemoteAddr)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create session")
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

		// Return JSON response
		response := models.LoginResponse{
			User:      *user,
			SessionID: session.SessionID,
		}
		utils.RespondWithSuccess(w, http.StatusOK, response)
	}
}

// LogoutUser handles user logout
func LogoutUser(AuthService *AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}

		// Get the session cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			// If no cookie, still return success but with a message
			// will never happen because of the authentication middleware
			utils.RespondWithSuccess(w, http.StatusOK, map[string]string{
				"message": "No active session to logout",
			})
			return
		}

		// Delete the session
		err = AuthService.SessionRepo.Delete(cookie.Value)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to logout")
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

		utils.RespondWithSuccess(w, http.StatusOK, map[string]string{
			"message": "Successfully logged out",
		})
	}
}
