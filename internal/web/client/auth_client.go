package client

import (
	"encoding/json"
	"errors"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/internal/models"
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
func (c *AuthClient) Login(email, password string) (string, error) {
	// Create login request
	loginReq := models.UserLogin{
		Email:    email,
		Password: password,
	}

	// Make API request
	resp, err := c.Client.MakeRequest("POST", "/auth/login", loginReq, nil)
	if err != nil {
		return "", err
	}

	// Check if login was successful
	if !resp.Success {
		return "", errors.New(resp.Error)
	}

	// Extract session ID
	var loginResp struct {
		SessionID string `json:"session_id"`
	}

	// Convert the data to proper structure
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return "", err
	}

	if err := json.Unmarshal(respData, &loginResp); err != nil {
		return "", err
	}

	return loginResp.SessionID, nil
}

// Register sends a registration request to the API
func (c *AuthClient) Register(username, email, password string) error {
	// Create registration request
	regReq := models.UserRegistration{
		Username: username,
		Email:    email,
		Password: password,
	}

	// Make API request
	resp, err := c.Client.MakeRequest("POST", "/auth/register", regReq, nil)
	if err != nil {
		return err
	}

	// Check if registration was successful
	if !resp.Success {
		return errors.New(resp.Error)
	}

	return nil
}

// Logout sends a logout request to the API
func (c *AuthClient) Logout(sessionCookie *http.Cookie) error {
	// Make API request with session cookie
	resp, err := c.Client.MakeRequest("POST", "/auth/logout", nil, []*http.Cookie{sessionCookie})
	if err != nil {
		return err
	}

	// Check if logout was successful
	if !resp.Success {
		return errors.New(resp.Error)
	}

	return nil
}
