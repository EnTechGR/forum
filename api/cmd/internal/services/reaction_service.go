// services/reaction_service.go
package services

import (
	"platform.zone01.gr/git/ychaniot/forum/internal/api/repositories"
)

type ReactionService struct {
	ReactionRepo *repositories.ReactionRepository
}

func NewReactionService(reactionRepo *repositories.ReactionRepository) *ReactionService {
	return &ReactionService{
		ReactionRepo: reactionRepo,
	}
}

// TogglePostReaction handles the logic to add/remove/change a post reaction
func (s *ReactionService) TogglePostReaction(userID, postID string, reactionType int) error {
	return s.ReactionRepo.ToggleReaction(userID, postID, "", reactionType)
}

// ToggleCommentReaction handles the logic to add/remove/change a comment reaction
func (s *ReactionService) ToggleCommentReaction(userID, commentID string, reactionType int) error {
	return s.ReactionRepo.ToggleReaction(userID, "", commentID, reactionType)
}
