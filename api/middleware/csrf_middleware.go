package middleware

import (
	"context"
	"errors"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/utils"
)

// Common CSRF errors
var (
	ErrCSRFTokenMissing = errors.New("CSRF token is missing")
	ErrCSRFTokenInvalid = errors.New("CSRF token is invalid")
)

// CSRFMiddleware provides Cross-Site Request Forgery protection
type CSRFMiddleware struct{}

// NewCSRFMiddleware creates a new CSRFMiddleware
func NewCSRFMiddleware() *CSRFMiddleware {
	return &CSRFMiddleware{}
}

// SetCSRFToken middleware adds a CSRF token to the response and context
// This should be used on routes that render forms or pages that will make AJAX requests
func (m *CSRFMiddleware) SetCSRFToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only set CSRF token on GET requests
		if r.Method == http.MethodGet {
			// Generate a new token
			token := utils.GenerateCSRFToken()

			// Set it as a cookie
			utils.SetCSRFCookie(w, r, token)

			// Add token to request context so it can be accessed in templates
			ctx := context.WithValue(r.Context(), "csrf_token", token)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		// For non-GET requests, just pass through
		next.ServeHTTP(w, r)
	})
}

// ProtectAgainstCSRF middleware validates CSRF tokens on state-changing requests
func (m *CSRFMiddleware) ProtectAgainstCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only check CSRF token for state-changing methods
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			// Get the token from the request (header or form)
			providedToken := utils.GetCSRFToken(r)
			if providedToken == "" {
				http.Error(w, ErrCSRFTokenMissing.Error(), http.StatusBadRequest)
				return
			}

			// Get expected token from cookie
			expectedToken, err := utils.GetCSRFCookie(r)
			if err != nil || expectedToken == "" {
				http.Error(w, ErrCSRFTokenMissing.Error(), http.StatusBadRequest)
				return
			}

			// Validate the token
			if !utils.ValidateCSRFToken(providedToken, expectedToken) {
				http.Error(w, ErrCSRFTokenInvalid.Error(), http.StatusForbidden)
				return
			}
		}

		// Token is valid or not required, proceed
		next.ServeHTTP(w, r)
	})
}

// GetCSRFToken returns the CSRF token from the request context
// Can be used in handlers to access the token for templates
func GetCSRFToken(r *http.Request) string {
	if token, ok := r.Context().Value("csrf_token").(string); ok {
		return token
	}
	return ""
}
