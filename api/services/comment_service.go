package services

import (
	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/api/repositories"
)

type CommentService struct {
	CommentRepo *repositories.CommentRepository
}

// NewCommentService creates a new CommentService
func NewCommentService(commentRepo *repositories.CommentRepository) *CommentService {
	return &CommentService{
		CommentRepo: commentRepo,
	}
}

// CreateComment creates a new comment
func (cs *CommentService) CreateComment(userID, username, postID, content string) (*models.Comment, error) {
	return cs.CommentRepo.Create(userID, username, postID, content)
}
