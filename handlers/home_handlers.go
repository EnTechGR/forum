package handlers

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"time"
)

// PostData represents the structure of post data from API
type PostData struct {
	PostID      string     `json:"post_id"`
	Username    string     `json:"username"`
	Categories  []Category `json:"categories"`
	PostContent string     `json:"post_content"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
	Comments    int        `json:"comments"`
	// Added fields for reactions (not from API)
	Likes    int
	Dislikes int
}

// Category represents a post category
type Category struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// APIResponse is the standard API response format
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Error   string      `json:"error,omitempty"`
}

// ReactionData represents reaction counts
type ReactionData struct {
	Likes    int `json:"likes"`
	Dislikes int `json:"dislikes"`
}

// IndexHandler renders the home page by fetching data from API endpoints
func IndexHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only handle the root path
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		// Only allow GET method
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// 1. Fetch posts from the API
		posts, err := fetchPosts(r)
		if err != nil {
			log.Printf("Error fetching posts: %v", err)
			http.Error(w, "Error fetching posts", http.StatusInternalServerError)
			return
		}

		// 2. For each post, fetch reaction data
		for i := range posts {
			likes, dislikes, err := fetchReactions(posts[i].PostID, r)
			if err != nil {
				// Continue with zero reactions rather than failing
				posts[i].Likes = 0
				posts[i].Dislikes = 0
			} else {
				posts[i].Likes = likes
				posts[i].Dislikes = dislikes
			}
		}

		// 3. Prepare template data
		data := map[string]interface{}{
			"Title": "Forum Test",
			"Posts": posts,
		}

		// 4. Parse the template
		tmpl, err := template.ParseFiles(filepath.Join("templates", "index.html"))
		if err != nil {
			log.Printf("Error parsing template: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// 5. Execute the template
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		err = tmpl.Execute(w, data)
		if err != nil {
			log.Printf("Error executing template: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
}

// fetchPosts gets posts from the API endpoint
func fetchPosts(r *http.Request) ([]PostData, error) {
	// Use the same host as the incoming request
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	url := fmt.Sprintf("%s://%s/api/posts", scheme, r.Host)

	// Create a request to the posts API
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Forward cookies for authentication if present
	for _, cookie := range r.Cookies() {
		req.AddCookie(cookie)
	}

	// Send the request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Parse the response
	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return nil, err
	}

	// Check if the response was successful
	if !apiResp.Success {
		return nil, fmt.Errorf("API error: %s", apiResp.Error)
	}

	// Convert the data to our posts structure
	dataBytes, err := json.Marshal(apiResp.Data)
	if err != nil {
		return nil, err
	}

	var posts []PostData
	err = json.Unmarshal(dataBytes, &posts)
	if err != nil {
		return nil, err
	}

	return posts, nil
}

// fetchReactions gets reaction data for a specific post
func fetchReactions(postID string, r *http.Request) (int, int, error) {
	// Use the same host as the incoming request
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	url := fmt.Sprintf("%s://%s/api/posts/%s/reactions", scheme, r.Host, postID)

	// Create a request to the reactions API
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, 0, err
	}

	// Forward cookies for authentication if present
	for _, cookie := range r.Cookies() {
		req.AddCookie(cookie)
	}

	// Send the request
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	// Parse the response
	var apiResp APIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return 0, 0, err
	}

	// Check if the response was successful
	if !apiResp.Success {
		return 0, 0, fmt.Errorf("API error: %s", apiResp.Error)
	}

	// Try to directly extract reaction information
	dataMap, ok := apiResp.Data.(map[string]interface{})
	if ok {
		likesVal, likesOk := dataMap["likes"]
		dislikesVal, dislikesOk := dataMap["dislikes"]

		if likesOk && dislikesOk {
			// Convert to integers if possible
			likes, likesOk := likesVal.(float64)
			dislikes, dislikesOk := dislikesVal.(float64)

			if likesOk && dislikesOk {
				return int(likes), int(dislikes), nil
			}
		}
	}

	// Fallback to the marshaling method if the above fails
	reactionData, err := json.Marshal(apiResp.Data)
	if err != nil {
		return 0, 0, err
	}

	var reactions ReactionData
	err = json.Unmarshal(reactionData, &reactions)
	if err != nil {
		return 0, 0, err
	}

	return reactions.Likes, reactions.Dislikes, nil
}
