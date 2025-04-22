package models

// CSRFToken represents a CSRF token response
type CSRFToken struct {
	Token string `json:"csrf_token"`
}

// NewCSRFToken creates a new CSRFToken instance
func NewCSRFToken(token string) CSRFToken {
	return CSRFToken{
		Token: token,
	}
}
