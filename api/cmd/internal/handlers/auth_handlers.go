package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"platform.zone01.gr/git/ychaniot/forum/internal/api/errors"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/middleware"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/services"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/utils"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

// RegisterUser handles user registration
func RegisterUser(AuthService *services.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Parse request body
		var reg models.UserRegistration
		err := json.NewDecoder(r.Body).Decode(&reg)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidRequest.Error())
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
		user, err := AuthService.CreateUser(reg)
		if err != nil {
			switch err {
			case errors.ErrEmailTaken, errors.ErrUsernameTaken:
				utils.RespondWithError(w, http.StatusConflict, err.Error())
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, errors.ErrUsernameCreate.Error())
			}
			return
		}

		// Return success response
		utils.RespondWithSuccess(w, http.StatusCreated, user)
	}
}

// LoginUser handles user login
func LoginUser(AuthService *services.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Parse request body
		var login models.UserLogin
		err := json.NewDecoder(r.Body).Decode(&login)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, errors.ErrInvalidRequest.Error())
			return
		}

		// Validate request - basic required fields check
		if login.Email == "" || login.Password == "" {
			utils.RespondWithError(w, http.StatusBadRequest, errors.ErrEmptyField.Error())
			return
		}

		// Normalize email (convert to lowercase)
		login.Email = strings.ToLower(login.Email)

		// Basic email format validation
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(login.Email) {
			utils.RespondWithError(w, http.StatusUnauthorized, errors.ErrInvalidCredentials.Error())
			return
		}

		user, err := AuthService.AuthenticateUser(login)
		if err != nil {
			switch err {
			case errors.ErrInvalidCredentials, errors.ErrUserNotFound:
				utils.RespondWithError(w, http.StatusUnauthorized, errors.ErrInvalidCredentials.Error())
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, errors.ErrAuthFailed.Error())
			}
			return
		}

		// Create a new session
		session, err := AuthService.CreateSession(user.ID, r.RemoteAddr)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, errors.ErrSessionCreate.Error())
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
func LogoutUser(AuthService *services.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// Get the session cookie
		cookie, err := r.Cookie("session_id")
		if err != nil {
			// this will never happen because of requireAuth function in middleware
			// sending error response in case authentication fails
			utils.RespondWithError(w, http.StatusUnauthorized, errors.ErrRequireAuth.Error())
			return
		}

		// Delete the session
		err = AuthService.DeleteSession(cookie.Value)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, errors.ErrLogoutFail.Error())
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

		utils.RespondWithSuccess(w, http.StatusOK, nil)
	}
}

// GetCurrentUser returns information about the currently authenticated user
func GetCurrentUser(AuthService *services.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Allow only post method
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, errors.ErrNotAllowed.Error())
			return
		}

		// The user will already be in the context thanks to the RequireAuth middleware
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, errors.ErrRequireAuth.Error())
			return
		}

		// Return the user data
		utils.RespondWithSuccess(w, http.StatusOK, user)
	}
}
