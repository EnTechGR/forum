package utils

import (
	"net/http"
	"time"
)

// SetSessionCookie sets a session cookie with consistent settings
func SetSessionCookie(w http.ResponseWriter, sessionID string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   false, // Set to false for local development without HTTPS
		SameSite: http.SameSiteStrictMode,
	})
}

// ClearSessionCookie clears the session cookie
func ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   false, // Set to false for local development without HTTPS
		SameSite: http.SameSiteStrictMode,
	})
}

// Use this to add token to forms
func AddCSRFToken(w http.ResponseWriter, r *http.Request) string {
	token := GenerateUUID()

	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // Change to false for local development
		SameSite: http.SameSiteStrictMode,
		MaxAge:   3600, // 1 hour
	})

	return token
}
