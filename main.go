package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3" // SQLite driver - necessary for database connection
)

// Models based on schema
type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    int       `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Post struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	UserID    int       `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type PostReaction struct {
	ID           int       `json:"id"`
	PostID       int       `json:"post_id"`
	UserID       int       `json:"user_id"`
	ReactionType int       `json:"reaction_type"`
	CreatedAt    time.Time `json:"created_at"`
}

type CommentReaction struct {
	ID           int       `json:"id"`
	CommentID    int       `json:"comment_id"`
	UserID       int       `json:"user_id"`
	ReactionType int       `json:"reaction_type"`
	CreatedAt    time.Time `json:"created_at"`
}

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type PostCategory struct {
	PostID     int `json:"post_id"`
	CategoryID int `json:"category_id"`
}

// Global database connection
var db *sql.DB

// Initialize database
func initDB() error {
	var err error
	
	// Remove old database if exists
	os.Remove("forum.db")
	
	// Open database connection
	db, err = sql.Open("sqlite3", "forum.db")
	if err != nil {
		return err
	}

	// Create tables according to the schema
	createTableQueries := []string{
		`CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE sessions (
			id TEXT PRIMARY KEY,
			user_id INTEGER NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users (id)
		)`,
		`CREATE TABLE posts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users (id)
		)`,
		`CREATE TABLE comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts (id),
			FOREIGN KEY (user_id) REFERENCES users (id)
		)`,
		`CREATE TABLE categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			description TEXT
		)`,
		`CREATE TABLE post_categories (
			post_id INTEGER NOT NULL,
			category_id INTEGER NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts (id),
			FOREIGN KEY (category_id) REFERENCES categories (id)
		)`,
		`CREATE TABLE post_reactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			reaction_type INTEGER NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts (id),
			FOREIGN KEY (user_id) REFERENCES users (id)
		)`,
		`CREATE TABLE comment_reactions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			comment_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			reaction_type INTEGER NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (comment_id) REFERENCES comments (id),
			FOREIGN KEY (user_id) REFERENCES users (id)
		)`,
	}

	for _, query := range createTableQueries {
		_, err = db.Exec(query)
		if err != nil {
			return err
		}
	}

	// Insert sample data
	seedData()

	return nil
}

// Seed database with initial data
func seedData() {
	// Insert sample users
	db.Exec("INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)", 
		"user1", "user1@example.com", "hashed_password_1")
	db.Exec("INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)", 
		"user2", "user2@example.com", "hashed_password_2")

	// Insert sample categories
	db.Exec("INSERT INTO categories (name, description) VALUES (?, ?)", 
		"Technology", "All tech related posts")
	db.Exec("INSERT INTO categories (name, description) VALUES (?, ?)", 
		"Science", "Scientific discussions")

	// Insert sample posts
	db.Exec("INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)", 
		1, "First Post", "This is the content of the first post")
	db.Exec("INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)", 
		2, "Second Post", "This is the content of the second post")

	// Associate posts with categories
	db.Exec("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)", 1, 1)
	db.Exec("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)", 2, 2)

	// Insert sample comments
	db.Exec("INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)", 
		1, 2, "Great post!")
	db.Exec("INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)", 
		2, 1, "Interesting thoughts!")

	// Insert sample reactions
	db.Exec("INSERT INTO post_reactions (post_id, user_id, reaction_type) VALUES (?, ?, ?)", 
		1, 2, 1) // Like
	db.Exec("INSERT INTO comment_reactions (comment_id, user_id, reaction_type) VALUES (?, ?, ?)", 
		1, 1, 1) // Like
}

// Helper functions
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Error marshalling JSON"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func getIDFromPath(path string) (int, error) {
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		return 0, fmt.Errorf("invalid path")
	}
	
	// Get last non-empty part of the path
	var lastPart string
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" {
			lastPart = parts[i]
			break
		}
	}
	
	// Convert to integer
	id, err := strconv.Atoi(lastPart)
	if err != nil {
		return 0, err
	}
	
	return id, nil
}

// API Handlers
// Users handler
func handleUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Check if requesting a specific user
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) > 2 && parts[2] != "" {
			// Get specific user
			id, err := strconv.Atoi(parts[2])
			if err != nil {
				respondWithError(w, http.StatusBadRequest, "Invalid user ID")
				return
			}
			getUserByID(w, r, id)
		} else {
			// Get all users
			getAllUsers(w, r)
		}
	case http.MethodPost:
		// Create new user
		createUser(w, r)
	default:
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func getAllUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, username, email, created_at FROM users")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		var createdAt string
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &createdAt); err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		u.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		users = append(users, u)
	}

	respondWithJSON(w, http.StatusOK, users)
}

func getUserByID(w http.ResponseWriter, r *http.Request, id int) {
	var u User
	var createdAt string
	err := db.QueryRow("SELECT id, username, email, created_at FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Username, &u.Email, &createdAt)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "User not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	
	u.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	respondWithJSON(w, http.StatusOK, u)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var u User
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&u); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if u.Username == "" || u.Email == "" || u.PasswordHash == "" {
		respondWithError(w, http.StatusBadRequest, "Username, email, and password are required")
		return
	}

	result, err := db.Exec("INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)",
		u.Username, u.Email, u.PasswordHash)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	u.ID = int(id)
	u.CreatedAt = time.Now()
	respondWithJSON(w, http.StatusCreated, u)
}

// Posts handler
func handlePosts(w http.ResponseWriter, r *http.Request) {
	// Extract path parts
	parts := strings.Split(r.URL.Path, "/")
	
	// Check if we're dealing with posts or a specific post
	if len(parts) > 2 && parts[2] != "" {
		// We have a specific post ID
		postID, err := strconv.Atoi(parts[2])
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid post ID")
			return
		}
		
		// Check if we're dealing with comments or reactions on this post
		if len(parts) > 3 && parts[3] != "" {
			switch parts[3] {
			case "comments":
				handlePostComments(w, r, postID)
				return
			case "reactions":
				handlePostReactions(w, r, postID)
				return
			default:
				respondWithError(w, http.StatusNotFound, "Resource not found")
				return
			}
		}
		
		// Handle the specific post
		handlePostByID(w, r, postID)
		return
	}
	
	// Handle all posts
	switch r.Method {
	case http.MethodGet:
		getAllPosts(w, r)
	case http.MethodPost:
		createPost(w, r)
	default:
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func getAllPosts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username
                           FROM posts p
                           JOIN users u ON p.user_id = u.id
                           ORDER BY p.created_at DESC`)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	type PostWithAuthor struct {
		Post
		Author string `json:"author"`
	}

	var posts []PostWithAuthor
	for rows.Next() {
		var p PostWithAuthor
		var createdAt string
		if err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &createdAt, &p.Author); err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		p.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		posts = append(posts, p)
	}

	respondWithJSON(w, http.StatusOK, posts)
}

func handlePostByID(w http.ResponseWriter, r *http.Request, id int) {
	switch r.Method {
	case http.MethodGet:
		getPostByID(w, r, id)
	// Add other methods as needed (PUT, DELETE)
	default:
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func getPostByID(w http.ResponseWriter, r *http.Request, id int) {
	type PostWithAuthor struct {
		Post
		Author string `json:"author"`
	}

	var p PostWithAuthor
	var createdAt string
	err := db.QueryRow(`SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.username
						FROM posts p
						JOIN users u ON p.user_id = u.id 
						WHERE p.id = ?`, id).
		Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &createdAt, &p.Author)
	
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "Post not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	
	p.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	respondWithJSON(w, http.StatusOK, p)
}

func createPost(w http.ResponseWriter, r *http.Request) {
	var p Post
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&p); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if p.UserID == 0 || p.Title == "" || p.Content == "" {
		respondWithError(w, http.StatusBadRequest, "User ID, title, and content are required")
		return
	}

	result, err := db.Exec("INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)",
		p.UserID, p.Title, p.Content)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	p.ID = int(id)
	p.CreatedAt = time.Now()
	respondWithJSON(w, http.StatusCreated, p)
}

// Comments handlers
func handlePostComments(w http.ResponseWriter, r *http.Request, postID int) {
	switch r.Method {
	case http.MethodGet:
		getCommentsForPost(w, r, postID)
	case http.MethodPost:
		createCommentForPost(w, r, postID)
	default:
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func getCommentsForPost(w http.ResponseWriter, r *http.Request, postID int) {
	rows, err := db.Query(`SELECT c.id, c.post_id, c.user_id, c.content, c.created_at, u.username
						  FROM comments c
						  JOIN users u ON c.user_id = u.id
						  WHERE c.post_id = ?
						  ORDER BY c.created_at`, postID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	type CommentWithAuthor struct {
		Comment
		Author string `json:"author"`
	}

	var comments []CommentWithAuthor
	for rows.Next() {
		var c CommentWithAuthor
		var createdAt string
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &createdAt, &c.Author); err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		c.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		comments = append(comments, c)
	}

	respondWithJSON(w, http.StatusOK, comments)
}

func createCommentForPost(w http.ResponseWriter, r *http.Request, postID int) {
	var c Comment
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&c); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	c.PostID = postID

	if c.UserID == 0 || c.Content == "" {
		respondWithError(w, http.StatusBadRequest, "User ID and content are required")
		return
	}

	result, err := db.Exec("INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)",
		c.PostID, c.UserID, c.Content)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.ID = int(id)
	c.CreatedAt = time.Now()
	respondWithJSON(w, http.StatusCreated, c)
}

// Categories handler
func handleCategories(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getCategories(w, r)
	case http.MethodPost:
		createCategory(w, r)
	default:
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func getCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, name, description FROM categories")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Description); err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		categories = append(categories, c)
	}

	respondWithJSON(w, http.StatusOK, categories)
}

func createCategory(w http.ResponseWriter, r *http.Request) {
	var c Category
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&c); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if c.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Category name is required")
		return
	}

	result, err := db.Exec("INSERT INTO categories (name, description) VALUES (?, ?)",
		c.Name, c.Description)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	c.ID = int(id)
	respondWithJSON(w, http.StatusCreated, c)
}

// Reactions handlers
func handlePostReactions(w http.ResponseWriter, r *http.Request, postID int) {
	switch r.Method {
	case http.MethodPost:
		addReactionToPost(w, r, postID)
	// Could add GET to retrieve all reactions
	default:
		respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func addReactionToPost(w http.ResponseWriter, r *http.Request, postID int) {
	var reaction PostReaction
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&reaction); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()
	
	reaction.PostID = postID

	if reaction.UserID == 0 {
		respondWithError(w, http.StatusBadRequest, "User ID is required")
		return
	}

	// Check if user already reacted to this post
	var existingID int
	err := db.QueryRow("SELECT id FROM post_reactions WHERE post_id = ? AND user_id = ?", 
		postID, reaction.UserID).Scan(&existingID)
	
	if err == nil {
		// User already reacted, update the reaction
		_, err = db.Exec("UPDATE post_reactions SET reaction_type = ? WHERE id = ?",
			reaction.ReactionType, existingID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		reaction.ID = existingID
	} else if err == sql.ErrNoRows {
		// New reaction
		result, err := db.Exec("INSERT INTO post_reactions (post_id, user_id, reaction_type) VALUES (?, ?, ?)",
			reaction.PostID, reaction.UserID, reaction.ReactionType)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}

		id, err := result.LastInsertId()
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, err.Error())
			return
		}
		reaction.ID = int(id)
	} else {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	reaction.CreatedAt = time.Now()
	respondWithJSON(w, http.StatusCreated, reaction)
}

// Main router function
func router(w http.ResponseWriter, r *http.Request) {
	// Basic routing based on path
	path := r.URL.Path
	
	// Route to appropriate handler based on path prefix
	if strings.HasPrefix(path, "/api/users") {
		handleUsers(w, r)
		return
	}
	
	if strings.HasPrefix(path, "/api/posts") {
		handlePosts(w, r)
		return
	}
	
	if strings.HasPrefix(path, "/api/categories") {
		handleCategories(w, r)
		return
	}
	
	// If we get here, the path wasn't matched
	respondWithError(w, http.StatusNotFound, "Resource not found")
}

func main() {
	// Initialize database
	err := initDB()
	if err != nil {
		log.Fatal("Database initialization failed:", err)
	}
	defer db.Close()

	// Use the router for all requests
	http.HandleFunc("/", router)

	// Start server
	port := ":8080"
	fmt.Println("Server started on port", port)
	log.Fatal(http.ListenAndServe(port, nil))
}