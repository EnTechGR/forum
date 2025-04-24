package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/web/client"
)

func Register(authClient *client.AuthClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Get CSRF token from cookie (if exists)
			csrfToken := authClient.GetCSRFToken(r)

			// Render register form with CSRF token
			data := map[string]interface{}{
				"CSRFToken": csrfToken,
			}
			Templates.ExecuteTemplate(w, "register.html", data)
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

			// Call the client to register, receiving CSRF token
			regResp, err := authClient.Register(username, email, password)
			if err != nil {
				http.Error(w, "Registration failed: "+err.Error(), http.StatusBadRequest)
				return
			}

			// Set CSRF token cookie
			http.SetCookie(w, &http.Cookie{
				Name:     "csrf_token",
				Value:    regResp.CSRFToken,
				Path:     "/",
				Expires:  time.Now().Add(24 * time.Hour),
				HttpOnly: false, // Allow JavaScript access
				Secure:   r.TLS != nil,
				SameSite: http.SameSiteStrictMode,
			})

			// Redirect to login page
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// If not GET or POST, return method not allowed
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func Login(authClient *client.AuthClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Get CSRF token from cookie (if exists)
			csrfToken := authClient.GetCSRFToken(r)

			// Render login form with CSRF token
			data := map[string]interface{}{
				"CSRFToken": csrfToken,
			}
			Templates.ExecuteTemplate(w, "login.html", data)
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
				http.Error(w, "Email and password are required", http.StatusBadRequest)
				return
			}

			loginResp, err := authClient.Login(email, password)
			if err != nil {
				http.Error(w, "Login failed: "+err.Error(), http.StatusUnauthorized)
				return
			}

			// Debug information
			fmt.Printf("Setting cookies - Session ID: %s, CSRF Token: %s\n",
				loginResp.SessionID, loginResp.CSRFToken)

			// Set the session cookie
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    loginResp.SessionID,
				Path:     "/",
				Expires:  time.Now().Add(24 * time.Hour),
				HttpOnly: true,
				Secure:   r.TLS != nil,
				SameSite: http.SameSiteStrictMode,
			})

			// Set the CSRF token cookie
			http.SetCookie(w, &http.Cookie{
				Name:     "csrf_token",
				Value:    loginResp.CSRFToken,
				Path:     "/",
				Expires:  time.Now().Add(24 * time.Hour),
				HttpOnly: false, // Allow JavaScript access
				Secure:   r.TLS != nil,
				SameSite: http.SameSiteStrictMode,
			})

			// Redirect to home page
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// If not GET or POST, return method not allowed
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func Logout(authClient *client.AuthClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get the session cookie
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			// Already logged out or cookie expired
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Get CSRF token from cookie
		csrfToken := authClient.GetCSRFToken(r)

		// Call the client to logout with CSRF token
		err = authClient.Logout(sessionCookie, csrfToken)
		if err != nil {
			// Even if API logout fails, continue with local logout
			// But log the error
			log.Printf("API logout failed: %v", err)
		}

		// Clear the session cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
		})

		// Clear the CSRF token cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "csrf_token",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: false,
		})

		// Redirect to home page
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
