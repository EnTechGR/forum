// web/handlers/home_handler.go
package handlers

import (
	"net/http"
	"text/template"

	"platform.zone01.gr/git/ychaniot/forum/internal/models"
	"platform.zone01.gr/git/ychaniot/forum/internal/web/client"
	"platform.zone01.gr/git/ychaniot/forum/internal/web/middleware"
)

type HomePageData struct {
	Categories []models.Category
	Posts      []models.PostResponse
	User       *models.User
}

var Templates = template.Must(template.ParseGlob("internal/web/templates/*.html"))

func HomePage(categoryClient *client.CategoryClient, postClient *client.PostClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			RenderErrorTemplate(w, http.StatusNotFound, "Page not found")
			return
		}

		// Get categories from API using the client
		categories, err := categoryClient.GetAllCategories()
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Get posts from API using the client
		posts, err := postClient.GetAllPosts()
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, err.Error())
			return
		}

		user := middleware.GetCurrentUser(r)

		var data = HomePageData{
			Categories: categories,
			Posts:      posts,
			User:       user,
		}

		err = Templates.ExecuteTemplate(w, "index.html", data)
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to render template")
			return
		}
	}
}
