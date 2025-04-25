package client

import (
	"encoding/json"
	"errors"

	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

type CategoryClient struct {
	Client *Client
}

// NewCategoryClient creates a new category client
func NewCategoryClient() *CategoryClient {
	return &CategoryClient{
		Client: NewClient(),
	}
}

// GetAllCategories retrieves all categories from the API
func (c *CategoryClient) GetAllCategories() ([]models.Category, error) {
	// Make API request
	resp, err := c.Client.MakeRequest("GET", "/categories", nil, nil)
	if err != nil {
		return nil, err
	}

	// Check if the request was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Convert the data to proper structure
	var categories []models.Category
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &categories); err != nil {
		return nil, err
	}

	return categories, nil
}
