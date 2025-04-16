package handlers

import (
	"net/http"
	"text/template"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/web/data"
)

type HomePageData struct {
	Categories []models.Category
	Posts      []models.PostResponse
	IsLogged   bool
}

var Templates = template.Must(template.ParseGlob("web/templates/*.html"))

func HomePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Get categories from API endpoint
	categories, err := data.FetchCategories()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get posts from API endpoint
	posts, err := data.FetchAllPosts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Check if user is logged from cookies
	_, err = r.Cookie("session_id")
	isLoggedIn := (err == nil)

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
