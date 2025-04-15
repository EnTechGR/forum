package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/models"
	"platform.zone01.gr/git/ychaniot/forum/repository"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

// AuthService handles authentication-related requests
type AuthService struct {
	UserRepo    *repository.UserRepository
	SessionRepo *repository.SessionRepository
}

// NewAuthService creates a new AuthService
func NewAuthService(userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository) *AuthService {
	return &AuthService{
		UserRepo:    userRepo,
		SessionRepo: sessionRepo,
	}
}

// RegisterUser handles user registration
func RegisterUser(authService *AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, config.ErrNotAllowed.Error())
			return
		}

		// Parse request body
		var reg models.UserRegistration
		err := json.NewDecoder(r.Body).Decode(&reg)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, config.ErrInvalidRequestBody.Error())
			return
		}

		// validate username
		err = utils.ValidateUsername(reg.Username)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// validate email
		err = utils.ValidateEmail(reg.Email)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// validate password
		err = utils.ValidatePassword(reg.Password)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Create user
		user, err := authService.UserRepo.Create(reg)
		if err != nil {
			switch err {
			case config.ErrEmailTaken:
				utils.RespondWithError(w, http.StatusConflict, config.ErrEmailTaken.Error())
			case config.ErrUsernameTaken:
				utils.RespondWithError(w, http.StatusConflict, config.ErrUsernameTaken.Error())
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, config.ErrInternal.Error())
			}
			return
		}

		// Return response
		utils.RespondWithJSON(w, http.StatusCreated, user)
	}
}

// LoginUser handles user login
func LoginUser(authService *AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, config.ErrNotAllowed.Error())
			return
		}

		// Parse request body
		var login models.UserLogin
		err := json.NewDecoder(r.Body).Decode(&login)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, config.ErrInvalidRequestBody.Error())
			return
		}

		// Validate request - basic required fields check
		if login.Email == "" || login.Password == "" {
			utils.RespondWithError(w, http.StatusBadRequest, config.ErrRequiredCredentials.Error())
			return
		}

		// Normalize email (convert to lowercase)
		login.Email = strings.ToLower(login.Email)

		// Basic email format validation
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(login.Email) {
			// Use generic error for security (don't reveal if email format is invalid)
			utils.RespondWithError(w, http.StatusUnauthorized, config.ErrInvalidCredentials.Error())
			return
		}

		user, err := authService.UserRepo.Authenticate(login)
		if err != nil {
			switch err {
			case config.ErrInvalidCredentials, config.ErrUserNotFound:
				utils.RespondWithError(w, http.StatusUnauthorized, config.ErrInvalidCredentials.Error())
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, config.ErrInternal.Error())
			}
			return
		}

		// Create a new session
		session, err := authService.SessionRepo.Create(user.ID, r.RemoteAddr)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, config.ErrSessionCreation.Error())
			return
		}
		// Set the session cookie
		utils.SetSessionCookie(w, session.SessionID, session.ExpiresAt)

		// Return JSON response only
		response := models.LoginResponse{
			User:      *user,
			SessionID: session.SessionID,
		}
		utils.RespondWithJSON(w, http.StatusOK, response)
	}
}

// LogoutUser handles user logout
func LogoutUser(authService *AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, config.ErrNotAllowed.Error())
			return
		}

		// Get the session cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			// If no cookie, nothing to do
			utils.RespondWithJSON(w, http.StatusOK, nil)
			return
		}

		// Delete the session
		err = authService.SessionRepo.Delete(cookie.Value)
		if err != nil && err != config.ErrSessionNotFound {
			utils.RespondWithError(w, http.StatusInternalServerError, config.ErrLogoutFailed.Error())
			return
		}

		// Clear the cookie
		utils.ClearSessionCookie(w)

		utils.RespondWithJSON(w, http.StatusOK, nil)
	}
}
