package services

import "forum/repositories"

type CommentService struct {
	CommentRepo *repositories.CommentRepository
}

// NewCommentService creates a new CommentService
func NewCommentService(commentRepo *repositories.CommentRepository) *CommentService {
	return &CommentService{
		CommentRepo: commentRepo,
	}
}
