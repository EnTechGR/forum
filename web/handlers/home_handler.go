// web/handlers/home_handler.go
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

		var isLoggedIn bool
		// Check if user is logged from cookies
		cookie, err := r.Cookie("session_id")
		if err != nil || cookie.Value == "" {
			isLoggedIn = false
		} else {
			isLoggedIn = true
		}

		var data = HomePageData{
			Categories: categories,
			Posts:      posts,
			IsLogged:   isLoggedIn,
		}

		err = Templates.ExecuteTemplate(w, "index.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
			return
		}
	}
}
