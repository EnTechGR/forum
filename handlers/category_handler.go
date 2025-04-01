package handlers

import (
	"net/http"

	"forum/services"
	"forum/utils"
)

func GetAllCategories(CategoryService *services.CategoryService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow GET method
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		categories, err := CategoryService.CategoryRepo.GetAllCategories()
		if err != nil {
			http.Error(w, "Failed to fetch categories: "+err.Error(), http.StatusInternalServerError)
			return
		}

		utils.RespondWithSuccess(w, http.StatusOK, categories)
	}
}
