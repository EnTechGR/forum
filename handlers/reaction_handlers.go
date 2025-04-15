package handlers

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/middleware"
	"platform.zone01.gr/git/ychaniot/forum/repository"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

// ReactionService handles reaction-related requests
type ReactionService struct {
	ReactionRepo *repository.ReactionRepository
	// Rate limiter for reactions
	reactionLimits   map[string][]time.Time
	reactionLimitMux sync.Mutex
}

// NewReactionService creates a new ReactionService
func NewReactionService(reactionRepo *repository.ReactionRepository) *ReactionService {
	return &ReactionService{
		ReactionRepo:     reactionRepo,
		reactionLimits:   make(map[string][]time.Time),
		reactionLimitMux: sync.Mutex{},
	}
}

// checkRateLimit checks if a user is within rate limits for reactions
// Returns true if the request should be allowed, false if it should be blocked
func (rs *ReactionService) checkRateLimit(userID string) bool {
	rs.reactionLimitMux.Lock()
	defer rs.reactionLimitMux.Unlock()

	now := time.Now()
	key := userID

	// Clean up old entries
	var validTimes []time.Time
	for _, t := range rs.reactionLimits[key] {
		if now.Sub(t) < 5*time.Second { // 5 second window
			validTimes = append(validTimes, t)
		}
	}

	rs.reactionLimits[key] = validTimes

	// Check if rate limit exceeded (max 5 reactions per 5 seconds)
	if len(validTimes) >= 5 {
		return false
	}

	// Add this request
	rs.reactionLimits[key] = append(rs.reactionLimits[key], now)
	return true
}

// HandlePostReaction manages reactions to posts (add/remove/toggle)
func (rs *ReactionService) HandlePostReaction() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get authenticated user
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Apply rate limiting
		if !rs.checkRateLimit(user.ID) {
			utils.RespondWithError(w, http.StatusTooManyRequests, "Rate limit exceeded. Please try again later.")
			return
		}

		// Get post ID from URL
		postID := r.PathValue("id")
		if postID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Post ID is required")
			return
		}

		// Parse reaction type from request body
		var reqBody struct {
			Type int `json:"type"`
		}

		err := json.NewDecoder(r.Body).Decode(&reqBody)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate reaction type
		if reqBody.Type != 1 && reqBody.Type != 2 {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid reaction type. Must be 1 (like) or 2 (dislike).")
			return
		}

		// Toggle the reaction
		likes, dislikes, status, err := rs.ReactionRepo.ToggleReaction(user.ID, postID, "", reqBody.Type)
		if err != nil {
			switch err {
			case config.ErrPostNotFound:
				utils.RespondWithError(w, http.StatusNotFound, "Post not found")
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to process reaction: "+err.Error())
			}
			return
		}

		// Return the updated counts and status
		utils.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
			"likes":    likes,
			"dislikes": dislikes,
			"status":   status,
		})
	}
}

// HandleCommentReaction manages reactions to comments (add/remove/toggle)
func (rs *ReactionService) HandleCommentReaction() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST requests
		if r.Method != http.MethodPost {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get authenticated user
		user := middleware.GetCurrentUser(r)
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}

		// Apply rate limiting
		if !rs.checkRateLimit(user.ID) {
			utils.RespondWithError(w, http.StatusTooManyRequests, "Rate limit exceeded. Please try again later.")
			return
		}

		// Get comment ID from URL
		commentID := r.PathValue("id")
		if commentID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Comment ID is required")
			return
		}

		// Parse reaction type from request body
		var reqBody struct {
			Type int `json:"type"`
		}

		err := json.NewDecoder(r.Body).Decode(&reqBody)
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Validate reaction type
		if reqBody.Type != 1 && reqBody.Type != 2 {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid reaction type. Must be 1 (like) or 2 (dislike).")
			return
		}

		// Toggle the reaction
		likes, dislikes, status, err := rs.ReactionRepo.ToggleReaction(user.ID, "", commentID, reqBody.Type)
		if err != nil {
			switch err {
			case config.ErrCommentNotFound:
				utils.RespondWithError(w, http.StatusNotFound, "Comment not found")
			default:
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to process reaction: "+err.Error())
			}
			return
		}

		// Return the updated counts and status
		utils.RespondWithJSON(w, http.StatusOK, map[string]interface{}{
			"likes":    likes,
			"dislikes": dislikes,
			"status":   status,
		})
	}
}

// GetPostReactions gets the current reactions for a post
func (rs *ReactionService) GetPostReactions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get post ID from URL
		postID := r.PathValue("id")
		if postID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Post ID is required")
			return
		}

		// Get the counts
		likes, dislikes, err := rs.ReactionRepo.GetReactionCounts(postID, "")
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to get reaction counts: "+err.Error())
			return
		}

		// Get user's reaction if authenticated
		var userReaction int
		var hasReaction bool

		user := middleware.GetCurrentUser(r)
		if user != nil {
			userReaction, hasReaction, err = rs.ReactionRepo.GetUserReaction(user.ID, postID, "")
			if err != nil {
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to get user reaction: "+err.Error())
				return
			}
		}

		// Build response
		response := map[string]interface{}{
			"likes":    likes,
			"dislikes": dislikes,
		}

		if user != nil {
			response["user_reaction"] = nil
			if hasReaction {
				response["user_reaction"] = userReaction
			}
		}

		utils.RespondWithJSON(w, http.StatusOK, response)
	}
}

// GetCommentReactions gets the current reactions for a comment
func (rs *ReactionService) GetCommentReactions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET requests
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get comment ID from URL
		commentID := r.PathValue("id")
		if commentID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Comment ID is required")
			return
		}

		// Get the counts
		likes, dislikes, err := rs.ReactionRepo.GetReactionCounts("", commentID)
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to get reaction counts: "+err.Error())
			return
		}

		// Get user's reaction if authenticated
		var userReaction int
		var hasReaction bool

		user := middleware.GetCurrentUser(r)
		if user != nil {
			userReaction, hasReaction, err = rs.ReactionRepo.GetUserReaction(user.ID, "", commentID)
			if err != nil {
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to get user reaction: "+err.Error())
				return
			}
		}

		// Build response
		response := map[string]interface{}{
			"likes":    likes,
			"dislikes": dislikes,
		}

		if user != nil {
			response["user_reaction"] = nil
			if hasReaction {
				response["user_reaction"] = userReaction
			}
		}

		utils.RespondWithJSON(w, http.StatusOK, response)
	}
}
