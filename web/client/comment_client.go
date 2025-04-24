package client

import (
	"errors"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
)

type CommentClient struct {
	Client *Client
}

// NewCommentClient creates a new comment client
func NewCommentClient() *CommentClient {
	return &CommentClient{
		Client: NewClient(),
	}
}

// CreateComment creates a new comment
func (c *CommentClient) CreateComment(content, postID string, sessionCookie *http.Cookie, csrfToken string) error {
	// Create comment request
	commentReq := models.CreateCommentRequest{
		Content: content,
	}

	// Create headers with CSRF token
	headers := map[string]string{
		"X-CSRF-Token": csrfToken,
	}

	// Make API request with CSRF token
	resp, err := c.Client.MakeRequestWithHeaders(
		"POST",
		"/posts/"+postID+"/comment",
		commentReq,
		[]*http.Cookie{sessionCookie},
		headers,
	)
	if err != nil {
		return err
	}

	// Check if comment creation was successful
	if !resp.Success {
		return errors.New(resp.Error)
	}

	return nil
}
