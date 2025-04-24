package client

import (
	"encoding/json"
	"errors"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
)

type PostClient struct {
	Client *Client
}

// NewPostClient creates a new post client
func NewPostClient() *PostClient {
	return &PostClient{
		Client: NewClient(),
	}
}

// GetAllPosts retrieves all posts from the API
func (c *PostClient) GetAllPosts() ([]models.PostResponse, error) {
	// Make API request
	resp, err := c.Client.MakeRequest("GET", "/posts/all", nil, nil)
	if err != nil {
		return nil, err
	}

	// Check if the request was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Convert the data to proper structure
	var posts []models.PostResponse
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &posts); err != nil {
		return nil, err
	}

	return posts, nil
}

// GetPostByID retrieves a post by its ID from the API
func (c *PostClient) GetPostByID(postID string) (*models.SinglePostResponse, error) {
	// Make API request
	resp, err := c.Client.MakeRequest("GET", "/posts/"+postID, nil, nil)
	if err != nil {
		return nil, err
	}

	// Check if the request was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Convert the data to proper structure
	var post models.SinglePostResponse
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &post); err != nil {
		return nil, err
	}

	return &post, nil
}

// GetPostsByCategory retrieves posts by category from the API
func (c *PostClient) GetPostsByCategory(categoryID string) ([]models.PostResponse, error) {
	// Make API request
	resp, err := c.Client.MakeRequest("GET", "/categories/"+categoryID+"/posts", nil, nil)
	if err != nil {
		return nil, err
	}

	// Check if the request was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Convert the data to proper structure
	var posts []models.PostResponse
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &posts); err != nil {
		return nil, err
	}

	return posts, nil
}

// CreatePost creates a new post
func (c *PostClient) CreatePost(post models.CreatePostRequest, sessionCookie *http.Cookie, csrfToken string) (*models.PostResponse, error) {
	// Create headers with CSRF token
	headers := map[string]string{
		"X-CSRF-Token": csrfToken,
	}

	// Make API request with CSRF token
	resp, err := c.Client.MakeRequestWithHeaders(
		"POST",
		"/posts",
		post,
		[]*http.Cookie{sessionCookie},
		headers,
	)
	if err != nil {
		return nil, err
	}

	// Check if the request was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Convert the data to proper structure
	var createdPost models.PostResponse
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &createdPost); err != nil {
		return nil, err
	}

	return &createdPost, nil
}

// GetUserPosts retrieves posts by user
func (c *PostClient) GetUserPosts(sessionCookie *http.Cookie, csrfToken string) ([]models.PostResponse, error) {
	// Create headers with CSRF token
	headers := map[string]string{
		"X-CSRF-Token": csrfToken,
	}

	// Make API request with CSRF token
	resp, err := c.Client.MakeRequestWithHeaders(
		"GET",
		"/user/posts",
		nil,
		[]*http.Cookie{sessionCookie},
		headers,
	)
	if err != nil {
		return nil, err
	}

	// Check if the request was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Convert the data to proper structure
	var posts []models.PostResponse
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &posts); err != nil {
		return nil, err
	}

	return posts, nil
}

// GetUserLikedPosts retrieves posts liked by user
func (c *PostClient) GetUserLikedPosts(sessionCookie *http.Cookie, csrfToken string) ([]models.PostResponse, error) {
	// Create headers with CSRF token
	headers := map[string]string{
		"X-CSRF-Token": csrfToken,
	}

	// Make API request with CSRF token
	resp, err := c.Client.MakeRequestWithHeaders(
		"GET",
		"/user/liked-posts",
		nil,
		[]*http.Cookie{sessionCookie},
		headers,
	)
	if err != nil {
		return nil, err
	}

	// Check if the request was successful
	if !resp.Success {
		return nil, errors.New(resp.Error)
	}

	// Convert the data to proper structure
	var posts []models.PostResponse
	respData, err := json.Marshal(resp.Data)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(respData, &posts); err != nil {
		return nil, err
	}

	return posts, nil
}
