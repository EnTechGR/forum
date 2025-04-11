package services

import "platform.zone01.gr/git/ychaniot/forum/api/repositories"

type CategoryService struct {
	CategoryRepo *repositories.CategoryRepository
}

func NewCategoryService(categoryRepo *repositories.CategoryRepository) *CategoryService {
	return &CategoryService{CategoryRepo: categoryRepo}
}
