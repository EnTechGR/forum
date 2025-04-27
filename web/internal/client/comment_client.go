package client

import (
	"errors"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/internal/models"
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
func (c *CommentClient) CreateComment(content, postID string, sessionCookie *http.Cookie) error {
	// Create comment request
	commentReq := models.CreateCommentRequest{
		Content: content,
	}

	// Make API request
	resp, err := c.Client.MakeRequest("POST", "/posts/"+postID+"/comment", commentReq, []*http.Cookie{sessionCookie})
	if err != nil {
		return err
	}

	// Check if comment creation was successful
	if !resp.Success {
		return errors.New(resp.Error)
	}

	return nil
}
