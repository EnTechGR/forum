package handlers

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/internal/models"
	"platform.zone01.gr/git/ychaniot/forum/internal/web/client"
	"platform.zone01.gr/git/ychaniot/forum/internal/web/middleware"
)

type SinglePostData struct {
	Post models.SinglePostResponse
	User *models.User
}

func GetPost(postClient *client.PostClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			// Render post form
			RenderErrorTemplate(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		// Get post ID from URL
		postID := r.PathValue("post_id")

		// Use client to fetch post
		post, err := postClient.GetPostByID(postID)
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to get post: "+err.Error())
			return
		}

		user := middleware.GetCurrentUser(r)

		data := SinglePostData{
			Post: *post,
			User: user,
		}

		// Render the post template with the post data
		err = Templates.ExecuteTemplate(w, "post.html", data)
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to render template")
		}
	}
}

// GetPostByCategory retrieves posts by category from the API
func GetPostByCategory(postClient *client.PostClient, categoryClient *client.CategoryClient) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			// Render post form
			RenderErrorTemplate(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}

		categories, err := categoryClient.GetAllCategories()
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to fetch categories: "+err.Error())
			return
		}

		// Get category ID from URL
		categoryID := r.PathValue("category_id")

		// Use client to fetch posts by category
		posts, err := postClient.GetPostsByCategory(categoryID)
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to fetch posts: "+err.Error())
			return
		}

		user := middleware.GetCurrentUser(r)

		data := struct {
			Categories []models.Category
			Posts      []models.PostResponse
			User       *models.User
		}{
			Categories: categories,
			Posts:      posts,
			User:       user,
		}

		err = Templates.ExecuteTemplate(w, "index.html", data)
		if err != nil {
			RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to render template")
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
				RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to fetch categories: "+err.Error())
				return
			}

			// Redirect to homepage if not user (This is in case somehow middleware is bypassed)
			user := middleware.GetCurrentUser(r)
			if user == nil {
				http.Redirect(w, r, "/", http.StatusSeeOther)
			}

			data := struct {
				Categories []models.Category
			}{
				Categories: categories,
			}

			err = Templates.ExecuteTemplate(w, "create_post.html", data)
			if err != nil {
				RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to render template")
				return
			}
			return
		}

		if r.Method == http.MethodPost {
			// Parse form data
			if err := r.ParseForm(); err != nil {
				RenderErrorTemplate(w, http.StatusBadRequest, "Failed to parse form")
				return
			}

			content := r.FormValue("content")
			categoryNames := r.Form["categories"] // This will get multiple selected values

			// Validate form data
			if content == "" || len(categoryNames) == 0 {
				RenderErrorTemplate(w, http.StatusBadRequest, "Content, and category are required")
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
				RenderErrorTemplate(w, http.StatusInternalServerError, "Failed to create post: "+err.Error())
				return
			}

			// Redirect to the newly created post page
			http.Redirect(w, r, "/posts/"+post.ID, http.StatusSeeOther)
			return
		}
	}
}
