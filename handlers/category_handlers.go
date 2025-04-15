package handlers

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/models"
	"platform.zone01.gr/git/ychaniot/forum/repository"
	"platform.zone01.gr/git/ychaniot/forum/utils"
)

// CategoryService handles category-related requests
type CategoryService struct {
	CategoryRepo *repository.CategoryRepository
}

// NewCategoryService creates a new CategoryService
func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{
		CategoryRepo: categoryRepo,
	}
}

// GetAllCategories handles GET requests to /api/categories endpoint
func GetAllCategories(cs *CategoryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// This handler is for the exact path /api/categories
		if r.URL.Path != "/api/categories" {
			utils.RespondWithError(w, http.StatusNotFound, "Not found")
			return
		}

		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get all categories
		categories, err := cs.CategoryRepo.GetAllCategories()
		if err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve categories: "+err.Error())
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, categories)
	}
}

// GetCategoryByID handles GET requests to /api/categories/{id} endpoint
func GetCategoryByID(cs *CategoryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			utils.RespondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Extract category ID from the URL using PathValue
		categoryID := r.PathValue("id")
		if categoryID == "" {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid category ID")
			return
		}

		// Get category by ID
		var categoryName string
		var err error

		categoryName, err = cs.CategoryRepo.GetCategoryName(categoryID)
		if err != nil {
			if err == config.ErrCategoryNotFound {
				utils.RespondWithError(w, http.StatusNotFound, "Category not found")
			} else {
				utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve category: "+err.Error())
			}
			return
		}

		// Build response
		category := models.Category{
			ID:   categoryID,
			Name: categoryName,
		}

		utils.RespondWithJSON(w, http.StatusOK, category)
	}
}
