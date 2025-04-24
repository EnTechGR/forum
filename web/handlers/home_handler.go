package handlers

import (
	"net/http"
	"text/template"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/web/client"
)

type HomePageData struct {
	Categories []models.Category
	Posts      []models.PostResponse
	IsLogged   bool
	CSRFToken  string // Added CSRF token
}

var Templates = template.Must(template.ParseGlob("web/templates/*.html"))

func HomePage(categoryClient *client.CategoryClient, postClient *client.PostClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			RenderErrorTemplate(w, http.StatusNotFound, "Page not found")
			return
		}

		// Get categories from API using the client
		categories, err := categoryClient.GetAllCategories()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Get posts from API using the client
		posts, err := postClient.GetAllPosts()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		isLoggedIn := r.Context().Value("isLogged").(bool)

		// Get CSRF token from context
		var csrfToken string
		if tokenVal := r.Context().Value("CSRFToken"); tokenVal != nil {
			csrfToken = tokenVal.(string)
		}

		data := HomePageData{
			Categories: categories,
			Posts:      posts,
			IsLogged:   isLoggedIn,
			CSRFToken:  csrfToken,
		}

		err = Templates.ExecuteTemplate(w, "index.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
	}
}
