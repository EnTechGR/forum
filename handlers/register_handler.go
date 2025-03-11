package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
)

// RegisterPageHandler renders the registration page and handles form submission
// It uses httptest to send requests to the API endpoint
func RegisterPageHandler(authHandler *AuthHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Define the form data structure
		type formData struct {
			Username        string
			Email           string
			Password        string
			ConfirmPassword string
			Error           string
		}

		// Initialize form data
		data := formData{}

		switch r.Method {
		case http.MethodGet:
			// Just render the form for GET requests
			if err := Templates.ExecuteTemplate(w, "register.html", data); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return

		case http.MethodPost:
			// Process the form for POST requests
			err := r.ParseForm()
			if err != nil {
				http.Error(w, "Failed to parse form", http.StatusBadRequest)
				return
			}

			// Get form values
			data.Username = r.PostForm.Get("username")
			data.Email = r.PostForm.Get("email")
			data.Password = r.PostForm.Get("password")
			data.ConfirmPassword = r.PostForm.Get("confirm-password")

			// Client-side validation
			isValid := true

			// Validate username
			if strings.TrimSpace(data.Username) == "" {
				data.Error = "Username is required"
				isValid = false
			} else if len(data.Username) < 3 || len(data.Username) > 30 {
				data.Error = "Username must be between 3 and 30 characters"
				isValid = false
			}

			// Validate email
			if strings.TrimSpace(data.Email) == "" && isValid {
				data.Error = "Email is required"
				isValid = false
			}

			// Validate password
			if strings.TrimSpace(data.Password) == "" && isValid {
				data.Error = "Password is required"
				isValid = false
			} else if len(data.Password) < 8 && isValid {
				data.Error = "Password must be at least 8 characters long"
				isValid = false
			}

			// Validate password confirmation
			if data.Password != data.ConfirmPassword && isValid {
				data.Error = "Passwords do not match"
				isValid = false
			}

			if !isValid {
				// If validation failed, re-render the form with errors
				if err := Templates.ExecuteTemplate(w, "register.html", data); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
				return
			}

			// Create request payload for the API
			apiPayload := struct {
				Username string `json:"username"`
				Email    string `json:"email"`
				Password string `json:"password"`
			}{
				Username: data.Username,
				Email:    data.Email,
				Password: data.Password,
			}

			// Convert to JSON
			jsonPayload, err := json.Marshal(apiPayload)
			if err != nil {
				data.Error = "Failed to process registration data"
				if err := Templates.ExecuteTemplate(w, "register.html", data); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
				return
			}

			// Create a test request to send to the API handler
			apiReq, err := http.NewRequest("POST", "/api/auth/register", bytes.NewBuffer(jsonPayload))
			if err != nil {
				data.Error = "Failed to create registration request"
				if err := Templates.ExecuteTemplate(w, "register.html", data); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
				return
			}
			apiReq.Header.Set("Content-Type", "application/json")

			// Use a recorder to capture the response
			rr := httptest.NewRecorder()

			// Call the handler directly
			authHandler.Register(rr, apiReq)

			// Check the response
			resp := rr.Result()
			defer resp.Body.Close()

			// Handle the response similar to before
			if resp.StatusCode != http.StatusCreated {
				// Read the error message from the API response
				var errResponse struct {
					Error string `json:"error"`
				}
				if err := json.NewDecoder(resp.Body).Decode(&errResponse); err == nil && errResponse.Error != "" {
					data.Error = errResponse.Error
				} else {
					switch resp.StatusCode {
					case http.StatusConflict:
						data.Error = "Username or email is already taken"
					case http.StatusBadRequest:
						data.Error = "Invalid registration data"
					default:
						data.Error = "Registration failed: " + resp.Status
					}
				}

				if err := Templates.ExecuteTemplate(w, "register.html", data); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
				}
				return
			}

			// Registration successful, redirect to login page
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
	}
}
