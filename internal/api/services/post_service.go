package services

import (
	"platform.zone01.gr/git/ychaniot/forum/internal/api/repositories"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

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

// GetAllPosts retrieves all posts from the repository
func (ps *PostService) GetAllPosts() ([]models.PostResponse, error) {
	return ps.PostRepo.GetAllPosts()
}

// GetPostByID retrieves a post by its ID
func (ps *PostService) GetPostByID(postID string) (*models.SinglePostResponse, error) {
	return ps.PostRepo.GetPostWithComments(postID)
}

// GetPostsByCategoryID retrieves posts by category ID
func (ps *PostService) GetPostsByCategoryID(categoryID string) ([]models.PostResponse, error) {
	return ps.PostRepo.GetPostsByCategory(categoryID)
}

// GetCategoryIDByName retrieves the category ID by its name
func (ps *PostService) GetCategoryIDByName(categoryName string) (string, error) {
	return ps.CategoryRepo.GetCategoryID(categoryName)
}

// CreatePost creates a new post
func (ps *PostService) CreatePost(userID, username string, categoryIDs []string, content string) (*models.PostResponse, error) {
	return ps.PostRepo.Create(userID, username, categoryIDs, content)
}

// GetUserPosts retrieves posts by user ID
func (ps *PostService) GetUserPosts(userID string) ([]models.PostResponse, error) {
	return ps.PostRepo.GetPostsByUser(userID)
}

// GetUserLikedPosts retrieves liked posts by user ID
func (ps *PostService) GetUserLikedPosts(userID string) ([]models.PostResponse, error) {
	return ps.PostRepo.GetLikedPostsByUser(userID)
}
