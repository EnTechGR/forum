// repositories/test_helpers.go
package repositories

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"os"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// setupTestDB creates a temporary test database
func setupTestDB(t *testing.T) (*sql.DB, func()) {
	// Create a temporary file for the test database
	tmpFile, err := ioutil.TempFile("", "test-forum-*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	tmpFile.Close()
	dbPath := tmpFile.Name()

	// Connect to SQLite database
	db, err := sql.Open("sqlite3", dbPath+"?_foreign_keys=on")
	if err != nil {
		os.Remove(dbPath)
		t.Fatalf("Failed to open test database: %v", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		db.Close()
		os.Remove(dbPath)
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Create the test schema
	if err := createTestSchema(db); err != nil {
		db.Close()
		os.Remove(dbPath)
		t.Fatalf("Failed to create test schema: %v", err)
	}

	// Return the DB and a cleanup function
	return db, func() {
		db.Close()
		os.Remove(dbPath)
	}
}

// createTestSchema creates the necessary tables for testing
func createTestSchema(db *sql.DB) error {
	// Define test schema SQL
	schema := []string{
		// Users table
		`CREATE TABLE IF NOT EXISTS user (
			user_id TEXT PRIMARY KEY,
			username TEXT NOT NULL UNIQUE,
			email TEXT NOT NULL UNIQUE,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,

		// User authentication table
		`CREATE TABLE IF NOT EXISTS user_auth (
			user_id TEXT PRIMARY KEY,
			password_hash TEXT NOT NULL,
			FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE
		)`,

		// Categories table
		`CREATE TABLE IF NOT EXISTS categories (
			category_id TEXT PRIMARY KEY,
			category_name TEXT NOT NULL UNIQUE
		)`,

		// Posts table
		`CREATE TABLE IF NOT EXISTS posts (
			post_id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE
		)`,

		// Post categories
		`CREATE TABLE IF NOT EXISTS post_categories (
			post_id TEXT NOT NULL,
			category_id TEXT NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(post_id) ON DELETE CASCADE,
			FOREIGN KEY (category_id) REFERENCES categories(category_id) ON DELETE CASCADE
		)`,

		// Comments table
		`CREATE TABLE IF NOT EXISTS comments (
			comment_id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts(post_id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE
		)`,

		// Reactions table
		`CREATE TABLE IF NOT EXISTS reactions (
			reaction_id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			reaction_type INTEGER NOT NULL,
			comment_id TEXT,
			post_id TEXT,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE,
			FOREIGN KEY (comment_id) REFERENCES comments(comment_id) ON DELETE CASCADE,
			FOREIGN KEY (post_id) REFERENCES posts(post_id) ON DELETE CASCADE,
			CHECK ((post_id IS NULL AND comment_id IS NOT NULL) OR (post_id IS NOT NULL AND comment_id IS NULL))
		)`,

		// Sessions table
		`CREATE TABLE IF NOT EXISTS sessions (
			user_id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL UNIQUE,
			ip_address TEXT,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP NOT NULL,
			FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE
		)`,
	}

	// Execute each schema creation statement
	for _, stmt := range schema {
		_, err := db.Exec(stmt)
		if err != nil {
			return fmt.Errorf("failed to execute schema statement: %v", err)
		}
	}

	return nil
}

// insertTestCategories adds some test categories
func insertTestCategories(db *sql.DB) error {
	categories := []struct {
		ID   string
		Name string
	}{
		{"cat1", "General Discussion"},
		{"cat2", "Programming"},
		{"cat3", "Golang"},
	}

	for _, cat := range categories {
		_, err := db.Exec(
			"INSERT INTO categories (category_id, category_name) VALUES (?, ?)",
			cat.ID, cat.Name,
		)
		if err != nil {
			return fmt.Errorf("failed to insert test category: %v", err)
		}
	}

	return nil
}
