package services

import (
	"platform.zone01.gr/git/ychaniot/forum/internal/api/repositories"
	"platform.zone01.gr/git/ychaniot/forum/internal/models"
)

type CategoryService struct {
	CategoryRepo *repositories.CategoryRepository
}

func NewCategoryService(categoryRepo *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{CategoryRepo: categoryRepo}
}

// GetAllCategories retrieves all categories from the repository
func (cs *CategoryService) GetAllCategories() ([]models.Category, error) {
	return cs.CategoryRepo.GetAllCategories()
}
