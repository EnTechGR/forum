package utils

import (
	"crypto/subtle"
	"net/http"
)

// Constants for CSRF token handling
const (
	CSRFCookieName    = "csrf_token"
	CSRFHeaderName    = "X-CSRF-Token"
	CSRFFormFieldName = "csrf_token"
	CSRFCookieMaxAge  = 3600 // 1 hour in seconds
)

// GenerateCSRFToken creates a new CSRF token
// Uses existing UUID generation for strong randomness
func GenerateCSRFToken() string {
	return GenerateUUID()
}

// SetCSRFCookie sets a CSRF token as a cookie
func SetCSRFCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CSRFCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: false,        // Allow JavaScript to read it
		Secure:   r.TLS != nil, // Set Secure flag if using HTTPS
		SameSite: http.SameSiteStrictMode,
		MaxAge:   CSRFCookieMaxAge,
	})
}

// GetCSRFToken extracts the CSRF token from a request
// Checks both header and form values
func GetCSRFToken(r *http.Request) string {
	// First check header (common for AJAX requests)
	token := r.Header.Get(CSRFHeaderName)
	if token != "" {
		return token
	}

	// If not in header, check form value
	return r.FormValue(CSRFFormFieldName)
}

// GetCSRFCookie gets the CSRF token from the cookie
func GetCSRFCookie(r *http.Request) (string, error) {
	cookie, err := r.Cookie(CSRFCookieName)
	if err != nil {
		return "", err
	}
	return cookie.Value, nil
}

// ValidateCSRFToken checks if the provided token matches the expected token
// Uses constant-time comparison to prevent timing attacks
func ValidateCSRFToken(providedToken, expectedToken string) bool {
	// Don't trim or modify tokens - compare them in their raw form
	if providedToken == "" || expectedToken == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(providedToken), []byte(expectedToken)) == 1
}

// ClearCSRFCookie removes the CSRF cookie
func ClearCSRFCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     CSRFCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: false,
		MaxAge:   -1, // Expire immediately
	})
}
