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

// CreatePost handles the creation of a new post
func CreatePost(postClient *client.PostClient, categoryClient *client.CategoryClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {

			// Get all categories
			categories, err := categoryClient.GetAllCategories()
			if err != nil {
				http.Error(w, "Failed to fetch categories: "+err.Error(), http.StatusInternalServerError)
				return
			}

			// Check if user is logged in
			sessionCookie, _ := r.Cookie("session_id")
			isLogged := (sessionCookie != nil)

			data := struct {
				Categories []models.Category
				IsLogged   bool
			}{
				Categories: categories,
				IsLogged:   isLogged,
			}

			err = Templates.ExecuteTemplate(w, "create_post.html", data)
			if err != nil {
				http.Error(w, "Failed to render template", http.StatusInternalServerError)
				return
			}
			return
		}

		if r.Method == http.MethodPost {
			// Parse form data
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Failed to parse form", http.StatusBadRequest)
				return
			}

			content := r.FormValue("content")
			categoryNames := r.Form["categories"] // This will get multiple selected values

			// Validate form data
			if content == "" || len(categoryNames) == 0 {
				http.Error(w, "Content, and category are required", http.StatusBadRequest)
				return
			}

			// Create post request object
			postRequest := models.CreatePostRequest{
				CategoryNames: categoryNames,
				Content:       content,
			}

			// Get session cookie for authentication (if present)
			sessionCookie, _ := r.Cookie("session_id")

			// Call the client to create the post
			post, err := postClient.CreatePost(postRequest, sessionCookie)
			if err != nil {
				http.Error(w, "Failed to create post: "+err.Error(), http.StatusInternalServerError)
				return
			}

			// Redirect to the newly created post page
			http.Redirect(w, r, "/posts/"+post.ID, http.StatusSeeOther)
			return
		}
	}
}
