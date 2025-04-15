package repository

import (
	"database/sql"
	"fmt"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/models"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

type ReactionRepository struct {
	DB *sql.DB
}

func NewReactionRepository(db *sql.DB) *ReactionRepository {
	return &ReactionRepository{DB: db}
}

// ToggleReaction implements the logic to add/remove/change a reaction
// Returns a ReactionResponse with updated counts and status
func (r *ReactionRepository) ToggleReaction(userID, postID, commentID string, reactionType int) (*models.ReactionResponse, error) {
	// Start a transaction with serializable isolation for consistency
	tx, err := r.DB.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Validate that the post or comment exists first
	if postID != "" {
		var exists int
		err = tx.QueryRow("SELECT COUNT(*) FROM posts WHERE post_id = ?", postID).Scan(&exists)
		if err != nil {
			return nil, fmt.Errorf("failed to check post existence: %v", err)
		}
		if exists == 0 {
			return nil, config.ErrPostNotFound
		}
	} else if commentID != "" {
		var exists int
		err = tx.QueryRow("SELECT COUNT(*) FROM comments WHERE comment_id = ?", commentID).Scan(&exists)
		if err != nil {
			return nil, fmt.Errorf("failed to check comment existence: %v", err)
		}
		if exists == 0 {
			return nil, config.ErrCommentNotFound
		}
	} else {
		return nil, fmt.Errorf("either post_id or comment_id must be provided")
	}

	// Check if a reaction already exists
	var existingID string
	var existingType int
	var query string
	var args []interface{}

	if postID != "" {
		query = "SELECT reaction_id, reaction_type FROM reactions WHERE user_id = ? AND post_id = ?"
		args = []interface{}{userID, postID}
	} else {
		query = "SELECT reaction_id, reaction_type FROM reactions WHERE user_id = ? AND comment_id = ?"
		args = []interface{}{userID, commentID}
	}

	err = tx.QueryRow(query, args...).Scan(&existingID, &existingType)

	var reactionID string
	var status string
	now := time.Now()

	if err == sql.ErrNoRows {
		// No existing reaction, add a new one
		reactionID = utils.GenerateUUID()
		var execQuery string
		var execArgs []interface{}

		if postID != "" {
			execQuery = "INSERT INTO reactions (reaction_id, user_id, reaction_type, post_id, created_at) VALUES (?, ?, ?, ?, ?)"
			execArgs = []interface{}{reactionID, userID, reactionType, postID, now}
		} else {
			execQuery = "INSERT INTO reactions (reaction_id, user_id, reaction_type, comment_id, created_at) VALUES (?, ?, ?, ?, ?)"
			execArgs = []interface{}{reactionID, userID, reactionType, commentID, now}
		}

		_, err = tx.Exec(execQuery, execArgs...)
		if err != nil {
			return nil, fmt.Errorf("failed to insert reaction: %v", err)
		}

		status = "added"
	} else if err != nil {
		return nil, fmt.Errorf("failed to check existing reaction: %v", err)
	} else {
		// Reaction exists
		if existingType == reactionType {
			// Same reaction type, remove it
			var deleteQuery string
			if postID != "" {
				deleteQuery = "DELETE FROM reactions WHERE user_id = ? AND post_id = ?"
				args = []interface{}{userID, postID}
			} else {
				deleteQuery = "DELETE FROM reactions WHERE user_id = ? AND comment_id = ?"
				args = []interface{}{userID, commentID}
			}

			_, err = tx.Exec(deleteQuery, args...)
			if err != nil {
				return nil, fmt.Errorf("failed to delete reaction: %v", err)
			}

			status = "removed"
		} else {
			// Different reaction type, update it
			updateQuery := "UPDATE reactions SET reaction_type = ? WHERE reaction_id = ?"
			_, err = tx.Exec(updateQuery, reactionType, existingID)
			if err != nil {
				return nil, fmt.Errorf("failed to update reaction: %v", err)
			}

			reactionID = existingID
			status = "changed"
		}
	}

	// Get updated counts
	var countQuery string
	var countArgs []interface{}

	if postID != "" {
		countQuery = `
			SELECT 
				(SELECT COUNT(*) FROM reactions WHERE post_id = ? AND reaction_type = 1) as likes,
				(SELECT COUNT(*) FROM reactions WHERE post_id = ? AND reaction_type = 2) as dislikes
		`
		countArgs = []interface{}{postID, postID}
	} else {
		countQuery = `
			SELECT 
				(SELECT COUNT(*) FROM reactions WHERE comment_id = ? AND reaction_type = 1) as likes,
				(SELECT COUNT(*) FROM reactions WHERE comment_id = ? AND reaction_type = 2) as dislikes
		`
		countArgs = []interface{}{commentID, commentID}
	}

	var likes, dislikes int
	err = tx.QueryRow(countQuery, countArgs...).Scan(&likes, &dislikes)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated reaction counts: %v", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %v", err)
	}

	// Create and return response
	response := &models.ReactionResponse{
		Likes:    likes,
		Dislikes: dislikes,
		Status:   status,
	}

	return response, nil
}

// GetUserReaction gets the current reaction of a user on a post or comment
func (r *ReactionRepository) GetUserReaction(userID, postID, commentID string) (*int, error) {
	var query string
	var args []interface{}

	if postID != "" {
		query = "SELECT reaction_type FROM reactions WHERE user_id = ? AND post_id = ?"
		args = []interface{}{userID, postID}
	} else if commentID != "" {
		query = "SELECT reaction_type FROM reactions WHERE user_id = ? AND comment_id = ?"
		args = []interface{}{userID, commentID}
	} else {
		return nil, fmt.Errorf("either post_id or comment_id must be provided")
	}

	var reactionType int
	err := r.DB.QueryRow(query, args...).Scan(&reactionType)
	if err == sql.ErrNoRows {
		return nil, nil // No reaction found, return nil pointer
	} else if err != nil {
		return nil, err
	}

	return &reactionType, nil
}

// GetReactionCounts gets the current like and dislike counts for a post or comment
func (r *ReactionRepository) GetReactionCounts(postID, commentID string) (*models.ReactionCountResponse, error) {
	var query string
	var args []interface{}

	if postID != "" {
		query = `
			SELECT 
				(SELECT COUNT(*) FROM reactions WHERE post_id = ? AND reaction_type = 1) as likes,
				(SELECT COUNT(*) FROM reactions WHERE post_id = ? AND reaction_type = 2) as dislikes
		`
		args = []interface{}{postID, postID}
	} else if commentID != "" {
		query = `
			SELECT 
				(SELECT COUNT(*) FROM reactions WHERE comment_id = ? AND reaction_type = 1) as likes,
				(SELECT COUNT(*) FROM reactions WHERE comment_id = ? AND reaction_type = 2) as dislikes
		`
		args = []interface{}{commentID, commentID}
	} else {
		return nil, fmt.Errorf("either post_id or comment_id must be provided")
	}

	var likes, dislikes int
	err := r.DB.QueryRow(query, args...).Scan(&likes, &dislikes)
	if err != nil {
		return nil, err
	}

	counts := &models.ReactionCountResponse{
		Likes:    likes,
		Dislikes: dislikes,
	}

	return counts, nil
}

// GetReactionSummary gets both counts and user reaction in one call
func (r *ReactionRepository) GetReactionSummary(userID, postID, commentID string) (*models.ReactionCountResponse, error) {
	// First get the counts
	counts, err := r.GetReactionCounts(postID, commentID)
	if err != nil {
		return nil, err
	}

	// If we have a userID, get their reaction
	if userID != "" {
		userReaction, err := r.GetUserReaction(userID, postID, commentID)
		if err != nil {
			return nil, err
		}
		counts.UserReaction = userReaction
	}

	return counts, nil
}
