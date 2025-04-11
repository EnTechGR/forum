package services

import "platform.zone01.gr/git/ychaniot/forum/api/repositories"

type CommentService struct {
	CommentRepo *repositories.CommentRepository
}

// NewCommentService creates a new CommentService
func NewCommentService(commentRepo *repositories.CommentRepository) *CommentService {
	return &CommentService{
		CommentRepo: commentRepo,
	}
}
