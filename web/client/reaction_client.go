package client

import (
	"errors"
	"net/http"
)

type ReactionClient struct {
	Client *Client
}

// NewReactionClient creates a new reaction client
func NewReactionClient() *ReactionClient {
	return &ReactionClient{
		Client: NewClient(),
	}
}

// PostReaction adds a reaction to a post
func (c *ReactionClient) PostReaction(postID, reactionType string, sessionCookie *http.Cookie, csrfToken string) error {
	// Create headers with CSRF token
	headers := map[string]string{
		"X-CSRF-Token": csrfToken,
	}

	// Make API request with CSRF token
	resp, err := c.Client.MakeRequestWithHeaders(
		"POST",
		"/posts/"+postID+"/reactions/"+reactionType,
		nil,
		[]*http.Cookie{sessionCookie},
		headers,
	)
	if err != nil {
		return err
	}

	// Check if reaction posting was successful
	if !resp.Success {
		return errors.New(resp.Error)
	}

	return nil
}

// CommentReaction adds a reaction to a comment
func (c *ReactionClient) CommentReaction(commentID, reactionType string, sessionCookie *http.Cookie, csrfToken string) error {
	// Create headers with CSRF token
	headers := map[string]string{
		"X-CSRF-Token": csrfToken,
	}

	// Make API request with CSRF token
	resp, err := c.Client.MakeRequestWithHeaders(
		"POST",
		"/comments/"+commentID+"/reactions/"+reactionType,
		nil,
		[]*http.Cookie{sessionCookie},
		headers,
	)
	if err != nil {
		return err
	}

	// Check if reaction posting was successful
	if !resp.Success {
		return errors.New(resp.Error)
	}

	return nil
}
