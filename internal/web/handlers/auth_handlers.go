package handlers

import (
	"log"
	"net/http"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/internal/web/client"
	"platform.zone01.gr/git/ychaniot/forum/internal/web/middleware"
)

func Register(authClient *client.AuthClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// if user is already logged in redirect to homepage
			user := middleware.GetCurrentUser(r)
			if user != nil {
				http.Redirect(w, r, "/", http.StatusSeeOther)
			}
			// Render register form
			Templates.ExecuteTemplate(w, "register.html", nil)
			return
		}

		// Handle form submission
		if r.Method == http.MethodPost {
			// Parse form data
			if err := r.ParseForm(); err != nil {
				RenderErrorTemplate(w, http.StatusBadRequest, "Failed to parse form")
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

			// Call the client to register
			err := authClient.Register(username, email, password)
			if err != nil {
				http.Error(w, "Registration failed: "+err.Error(), http.StatusBadRequest)
				return
			}

			// Redirect to login page
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// If not GET or POST, return method not allowed
		RenderErrorTemplate(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func Login(authClient *client.AuthClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {

			// if a user is logged in redirect to homepage
			user := middleware.GetCurrentUser(r)
			if user != nil {
				http.Redirect(w, r, "/", http.StatusSeeOther)
			}
			// Render login form
			Templates.ExecuteTemplate(w, "login.html", nil)
			return
		}

		// Handle form submission
		if r.Method == http.MethodPost {
			// Parse form data
			if err := r.ParseForm(); err != nil {
				RenderErrorTemplate(w, http.StatusBadRequest, "Failed to parse form")
				return
			}

			email := r.FormValue("email")
			password := r.FormValue("password")

			// Validate form data
			if email == "" || password == "" {
				http.Error(w, "Email and password are required", http.StatusBadRequest)
				return
			}

			// Call the client to login
			sessionID, err := authClient.Login(email, password)
			if err != nil {
				http.Error(w, "Login failed: "+err.Error(), http.StatusUnauthorized)
				return
			}

			// Set the session cookie
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    sessionID,
				Path:     "/",
				Expires:  time.Now().Add(24 * time.Hour),
				HttpOnly: true,
				Secure:   false,
			})

			// Redirect to home page
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// If not GET or POST, return method not allowed
		RenderErrorTemplate(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func Logout(authClient *client.AuthClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			RenderErrorTemplate(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get the session cookie
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			// Already logged out or cookie expired
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Call the client to logout
		err = authClient.Logout(sessionCookie)
		if err != nil {
			// Even if API logout fails, continue with local logout
			// But log the error
			log.Printf("API logout failed: %v", err)
		}

		// Always clear the cookie on the web server
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
		})

		// Redirect to home page
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
