package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/web/middleware"
)

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Render registration form
		Templates.ExecuteTemplate(w, "register.html", nil)
		return
	}

	// Handle form submission
	if r.Method == http.MethodPost {
		// Parse form data
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}

		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		// Validate form data
		if username == "" || email == "" || password == "" || confirmPassword == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}
		if password != confirmPassword {
			http.Error(w, "Passwords do not match", http.StatusBadRequest)
			return
		}

		// Prepare user data for registration
		user := models.UserRegistration{
			Username: username,
			Email:    email,
			Password: password,
		}

		// Convert user data to JSON
		userData, err := json.Marshal(user)
		if err != nil {
			http.Error(w, "Failed to convert user data to JSON", http.StatusInternalServerError)
			return
		}

		body := bytes.NewBuffer(userData)

		resp, err := http.Post("http://localhost:8080/api/auth/register", "application/json", body)
		if err != nil {
			http.Error(w, "Failed to send registration request", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "Failed to read API response", http.StatusInternalServerError)
			return
		}

		var apiResponse models.APIResponse
		if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
			http.Error(w, "Failed to parse API response", http.StatusInternalServerError)
			return
		}

		if !apiResponse.Success {
			http.Error(w, apiResponse.Error, http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Render login form
		Templates.ExecuteTemplate(w, "login.html", nil)
		return
	}

	// Handle form submission
	if r.Method == http.MethodPost {
		// Parse form data
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		// Validate form data
		if email == "" || password == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}

		// prepare user data for registration
		login := models.UserLogin{
			Email:    email,
			Password: password,
		}

		// Convert login data to JSON
		loginData, err := json.Marshal(login)
		if err != nil {
			http.Error(w, "Failed to convert login data to JSON", http.StatusInternalServerError)
			return
		}

		// Create an io.Reader from the JSON data
		body := bytes.NewBuffer(loginData)

		// Send login request to API
		resp, err := http.Post("http://localhost:8080/api/auth/login", "application/json", body)
		if err != nil {
			http.Error(w, "Failed to send login request", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		// Read the response body
		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "Failed to read API response", http.StatusInternalServerError)
			return
		}

		// Parse the API response
		var apiResponse models.APIResponse
		if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
			http.Error(w, "Failed to parse API response", http.StatusInternalServerError)
			return
		}

		// Check if the login was successful
		if !apiResponse.Success {
			// Login failed, show error message
			http.Error(w, apiResponse.Error, http.StatusUnauthorized)
			return
		}

		// If you need to access the login response data (user info, session ID)
		responseData, err := json.Marshal(apiResponse.Data)
		if err != nil {
			http.Error(w, "Failed to process login data", http.StatusInternalServerError)
			return
		}

		var loginResponse models.LoginResponse
		if err := json.Unmarshal(responseData, &loginResponse); err != nil {
			http.Error(w, "Failed to process login data", http.StatusInternalServerError)
			return
		}

		// Set the session cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    loginResponse.SessionID,
			Path:     "/",
			Expires:  time.Now().Add(24 * time.Hour), // Set cookie expiration as needed
			Secure:   false,                          // Set to true if using HTTPS
			HttpOnly: true,
		})

		// Redirect to home page
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	// Send logout request to API
	resp, err := middleware.AuthRequest("POST", "http://localhost:8080/api/auth/logout", nil, r)
	if err != nil {
		http.Error(w, "Failed to send logout request", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Get response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read API response", http.StatusInternalServerError)
		return
	}

	// Parse the API response
	var apiResponse models.APIResponse
	if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
		http.Error(w, "Failed to parse API response", http.StatusInternalServerError)
		return
	}

	// Check if the API response is successful
	if !apiResponse.Success {
		http.Error(w, "Logout failed: "+apiResponse.Error, http.StatusInternalServerError)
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

	// Redirect to the home page
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
