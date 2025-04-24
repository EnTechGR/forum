package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
)

// AuthClient handles authentication-related API calls
type AuthClient struct {
	Client *Client
}

// NewAuthClient creates a new authentication client
func NewAuthClient() *AuthClient {
	return &AuthClient{
		Client: NewClient(),
	}
}

// Login sends a login request to the API
func (c *AuthClient) Login(email, password string) (*models.LoginResponse, error) {
	// Create login request
	loginReq := models.UserLogin{
		Email:    email,
		Password: password,
	}

	// Make API request
	resp, err := c.Client.MakeRequest("POST", "/auth/login", loginReq, nil)
	if err != nil {
		return nil, err
	}

	// Check if login was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Extract login response with session ID and CSRF token
	var loginResp models.LoginResponse
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &loginResp); err != nil {
		return nil, err
	}

	// Print response for debugging
	fmt.Printf("Login response: %+v\n", loginResp)

	return &loginResp, nil
}

// Register sends a registration request to the API
func (c *AuthClient) Register(username, email, password string) (*models.RegisterResponse, error) {
	// Create registration request
	regReq := models.UserRegistration{
		Username: username,
		Email:    email,
		Password: password,
	}

	// Make API request
	resp, err := c.Client.MakeRequest("POST", "/auth/register", regReq, nil)
	if err != nil {
		return nil, err
	}

	// Check if registration was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Extract registration response
	var regResp models.RegisterResponse

	// Convert the data to proper structure
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &regResp); err != nil {
		return nil, err
	}

	return &regResp, nil
}

// Logout sends a logout request to the API
func (c *AuthClient) Logout(sessionCookie *http.Cookie, csrfToken string) error {
	// Create headers with CSRF token
	headers := map[string]string{
		"X-CSRF-Token": csrfToken,
	}

	// Make API request with session cookie and CSRF token
	resp, err := c.Client.MakeRequestWithHeaders("POST", "/auth/logout", nil, []*http.Cookie{sessionCookie}, headers)
	if err != nil {
		return err
	}

	// Check if logout was successful
	if !resp.Success {
		return errors.New(resp.Error)
	}

	return nil
}

// GetCSRFToken retrieves the CSRF token from a cookie
func (c *AuthClient) GetCSRFToken(r *http.Request) string {
	csrfCookie, err := r.Cookie("csrf_token")
	if err != nil {
		return ""
	}
	return csrfCookie.Value
}
