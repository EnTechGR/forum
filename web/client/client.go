package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/config"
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
	// This is a wrapper around MakeRequestWithHeaders with no custom headers
	return c.MakeRequestWithHeaders(method, endpoint, body, cookies, nil)
}

// MakeRequestWithHeaders makes an API request with custom headers and handles the response
func (c *Client) MakeRequestWithHeaders(method, endpoint string, body interface{}, cookies []*http.Cookie, headers map[string]string) (*models.APIResponse, error) {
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

	// Set custom headers if provided
	if headers != nil {
		for key, value := range headers {
			req.Header.Set(key, value)
		}
	}

	// Add cookies if provided
	for _, cookie := range cookies {
		req.AddCookie(cookie)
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

	// Debug output
	fmt.Printf("API Response Status: %d\n", resp.StatusCode)
	fmt.Printf("API Response Headers: %+v\n", resp.Header)
	fmt.Printf("API Response Body (first 200 chars): %s\n", string(responseBody[:min(200, len(responseBody))]))

	// Check content type for error responses
	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") && resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API returned error (status %d): %s",
			resp.StatusCode, string(responseBody))
	}

	// Parse API response
	var apiResponse models.APIResponse
	if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse API response: %w", err)
	}

	return &apiResponse, nil
}

// Helper function to get min of two ints
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
