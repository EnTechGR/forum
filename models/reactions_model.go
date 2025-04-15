package models

import "time"

// Reaction represents a user's reaction to a post or comment
type Reaction struct {
	ID           string    `json:"reaction_id"`
	UserID       string    `json:"user_id"`
	ReactionType int       `json:"reaction_type"` // 1 for like, 2 for dislike
	PostID       string    `json:"post_id,omitempty"`
	CommentID    string    `json:"comment_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// ReactionInput represents the JSON structure for creating/updating a reaction
type ReactionInput struct {
	Type int `json:"type" binding:"required"` // 1 for like, 2 for dislike
}

// ReactionResponse represents the response after processing a reaction
type ReactionResponse struct {
	Likes    int    `json:"likes"`
	Dislikes int    `json:"dislikes"`
	Status   string `json:"status"` // "added", "removed", or "changed"
}

// ReactionCountResponse represents the current reaction counts for a post or comment
type ReactionCountResponse struct {
	Likes        int  `json:"likes"`
	Dislikes     int  `json:"dislikes"`
	UserReaction *int `json:"user_reaction,omitempty"` // nil if no reaction, 1 for like, 2 for dislike
}
