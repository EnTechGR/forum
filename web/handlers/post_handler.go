package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/models"
)

type SinglePostData struct {
	Post     models.SinglePostResponse
	IsLogged bool
}

func GetPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		// Render post form
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get post ID from URL
	postID := r.PathValue("post_id")

	// Make a GET request to the API endpoint
	resp, err := http.Get("http://localhost:8080/api/posts/" + postID)
	if err != nil {
		http.Error(w, "Failed to fetch post", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// Read the response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read API response", http.StatusInternalServerError)
		return
	}

	// Parse the response body
	var apiResponse models.APIResponse
	if err := json.Unmarshal(responseBody, &apiResponse); err != nil {
		http.Error(w, "Failed to parse API response", http.StatusInternalServerError)
		return
	}

	// Check if the API response is successful
	if !apiResponse.Success {
		http.Error(w, apiResponse.Error, http.StatusInternalServerError)
		return
	}

	// Convert the data to the desired type
	var post models.SinglePostResponse
	postData, err := json.Marshal(apiResponse.Data)
	if err != nil {
		http.Error(w, "Failed to process post data", http.StatusInternalServerError)
		return
	}
	if err := json.Unmarshal(postData, &post); err != nil {
		http.Error(w, "Failed to process post data", http.StatusInternalServerError)
		return
	}

	// Check if user is logged in
	_, err = r.Cookie("session_id")
	isLogged := (err == nil)

	data := SinglePostData{
		Post:     post,
		IsLogged: isLogged,
	}

	// Render the post template with the post data
	err = Templates.ExecuteTemplate(w, "post.html", data)
	if err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}
