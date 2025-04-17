package handlers

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
	"platform.zone01.gr/git/ychaniot/forum/web/client"
)

type SinglePostData struct {
	Post     models.SinglePostResponse
	IsLogged bool
}

func GetPost(postClient *client.PostClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			// Render post form
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get post ID from URL
		postID := r.PathValue("post_id")

		// Use client to fetch post
		post, err := postClient.GetPostByID(postID)
		if err != nil {
			http.Error(w, "Failed to fetch post: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Check if user is logged in
		// Get session cookie for authentication (if present)
		sessionCookie, _ := r.Cookie("session_id")
		isLogged := (sessionCookie != nil)

		data := SinglePostData{
			Post:     *post,
			IsLogged: isLogged,
		}

		// Render the post template with the post data
		err = Templates.ExecuteTemplate(w, "post.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
		}
	}
}

// GetPostByCategory retrieves posts by category from the API
func GetPostByCategory(postClient *client.PostClient, categoryClient *client.CategoryClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			// Render post form
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		categories, err := categoryClient.GetAllCategories()
		if err != nil {
			http.Error(w, "Failed to fetch categories: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Get category ID from URL
		categoryID := r.PathValue("category_id")

		// Use client to fetch posts by category
		posts, err := postClient.GetPostsByCategory(categoryID)
		if err != nil {
			http.Error(w, "Failed to fetch posts: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Check if user is logged in
		sessionCookie, _ := r.Cookie("session_id")
		isLogged := (sessionCookie != nil)

		data := struct {
			Categories []models.Category
			Posts      []models.PostResponse
			IsLogged   bool
		}{
			Categories: categories,
			Posts:      posts,
			IsLogged:   isLogged,
		}

		err = Templates.ExecuteTemplate(w, "index.html", data)
		if err != nil {
			http.Error(w, "Failed to render template", http.StatusInternalServerError)
		}
	}
}
