package repositories

import (
	"database/sql"
	"forum/utils"
	"time"
)

type ReactionRepository struct {
	DB *sql.DB
}

func NewReactionRepository(db *sql.DB) *ReactionRepository {
	return &ReactionRepository{DB: db}
}

// repositories/reaction_repository.go
// Add this method to your ReactionRepository struct

// ToggleReaction implements the logic to add/remove/change a reaction
func (r *ReactionRepository) ToggleReaction(userID, postID, commentID string, reactionType int) error {
	// Start a transaction
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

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
			return err
		}

	} else if err != nil {
		return err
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
				return err
			}

			// Commit and return early since we're just removing
			if err = tx.Commit(); err != nil {
				return err
			}

			return nil
		} else {
			// Different reaction type, update it
			updateQuery := "UPDATE reactions SET reaction_type = ? WHERE reaction_id = ?"
			_, err = tx.Exec(updateQuery, reactionType, existingID)
			if err != nil {
				return err
			}

			reactionID = existingID
		}
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return err
	}

	return nil
}
