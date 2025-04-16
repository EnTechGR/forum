package data

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
)

func FetchCategories() ([]models.Category, error) {
	// Make a GET request to the API endpoint
	response, err := http.Get("http://localhost:8080/api/categories")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	// read the response body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	// unmarshal the JSON response into APIResponse struct
	var apiResp models.APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, err
	}

	// check if the response is successful
	if !apiResp.Success {
		return nil, fmt.Errorf("API request failed: %s", apiResp.Error)
	}

	// convert the data to the desired type
	dataJSON, err := json.Marshal(apiResp.Data)
	if err != nil {
		return nil, err
	}

	// Parse data into categories slice
	var categories []models.Category
	if err := json.Unmarshal(dataJSON, &categories); err != nil {
		return nil, err
	}
	// return the categories
	return categories, nil
}

func FetchAllPosts() ([]models.PostResponse, error) {
	// Make a GET request to the API endpoint
	response, err := http.Get("http://localhost:8080/api/posts/all")
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	// read the response body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	// unmarshal the JSON response into APIResponse struct
	var apiResp models.APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, err
	}

	// check if the response is successful
	if !apiResp.Success {
		return nil, fmt.Errorf("API request failed: %s", apiResp.Error)
	}

	// convert the data to the desired type
	dataJSON, err := json.Marshal(apiResp.Data)
	if err != nil {
		return nil, err
	}

	// Parse data into categories slice
	var posts []models.PostResponse
	if err := json.Unmarshal(dataJSON, &posts); err != nil {
		return nil, err
	}
	// return the categories
	return posts, nil
}
