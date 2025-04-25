package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

type Client struct {
	APIBaseURL string
	Client     http.Client
}

func NewClient() *Client {
	return &Client{
		APIBaseURL: config.Config.BaseURL,
		Client:     http.Client{},
	}
}

// MakeRequest makes an API request and handles the response
func (c *Client) MakeRequest(method, endpoint string, body interface{}, cookies []*http.Cookie) (*models.APIResponse, error) {
	var bodyReader io.Reader

	// Prepare request body if provided
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewBuffer(jsonData)
	}

	// Create request
	req, err := http.NewRequest(method, c.APIBaseURL+endpoint, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers if body is provided
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Add cookies if provided
	for _, cookie := range cookies {
		if cookie != nil {
			req.AddCookie(cookie)
		}
	}

	// Send request
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse API response
	var apiResponse models.APIResponse
	if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse API response: %w", err)
	}

	return &apiResponse, nil
}
