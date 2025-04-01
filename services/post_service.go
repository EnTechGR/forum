package services

import "forum/repositories"

type PostService struct {
	PostRepo     *repositories.PostRepository
	CategoryRepo *repositories.CategoryRepository
}

// NewPostService creates a new PostService
func NewPostService(postRepo *repositories.PostRepository, categoryRepo *repositories.CategoryRepository) *PostService {
	return &PostService{
		PostRepo:     postRepo,
		CategoryRepo: categoryRepo,
	}
}
