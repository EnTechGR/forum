package database

import (
	"database/sql"
	"fmt"
	"forum/config"

	_ "github.com/mattn/go-sqlite3"
)

func createTables(db *sql.DB) error {
	// Start a transaction for atomicity
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback()

	// Define all table creation SQL statements
	tableStatements := []string{
		// Users table
		fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS user (
    		user_id TEXT PRIMARY KEY,
    		username TEXT NOT NULL UNIQUE 
        		CHECK (length(username) >= %d AND length(username) <= %d AND username GLOB '[a-zA-Z0-9_]*' AND username NOT GLOB '*[^a-zA-Z0-9_]*'),
    		email TEXT NOT NULL UNIQUE,
    		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`, config.MIN_USERNAME_LEN, config.MAX_USERNAME_LEN),

		// User authentication table
		fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS user_auth (
    		user_id TEXT PRIMARY KEY,
    		password_hash TEXT NOT NULL 
        		CHECK (length(password_hash) = %d),
    		FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE
		);`,config.PASSWORD_HASH_LEN),
		

		// Sessions table
		`CREATE TABLE IF NOT EXISTS sessions (
			user_id TEXT NOT NULL,
			session_id TEXT PRIMARY KEY,
			ip_address TEXT,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP NOT NULL,
			FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE
		);`,

		// Categories table
		`CREATE TABLE IF NOT EXISTS categories (
    		category_id TEXT PRIMARY KEY,
    		category_number INTEGER NOT NULL UNIQUE,
    		category_name TEXT NOT NULL UNIQUE
		);`,

		// Posts table
		`CREATE TABLE IF NOT EXISTS posts (
			post_id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			category_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE,
			FOREIGN KEY (category_id) REFERENCES categories(category_id) ON DELETE CASCADE
		);`,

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
		);`,

		// Reactions table
		`CREATE TABLE IF NOT EXISTS reactions (
    		reaction_id TEXT PRIMARY KEY,
    		user_id TEXT NOT NULL,
    		reaction_type INTEGER NOT NULL CHECK (reaction_type IN (1, 2)), -- 1 for like, 2 for dislike
    		comment_id TEXT,
    		post_id TEXT,
    		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    		FOREIGN KEY (user_id) REFERENCES user(user_id) ON DELETE CASCADE,
    		FOREIGN KEY (comment_id) REFERENCES comments(comment_id) ON DELETE CASCADE,
    		FOREIGN KEY (post_id) REFERENCES posts(post_id) ON DELETE CASCADE,
    		CHECK ((post_id IS NULL AND comment_id IS NOT NULL) OR (post_id IS NOT NULL AND comment_id IS NULL)),
    		UNIQUE(user_id, post_id),
    		UNIQUE(user_id, comment_id)
		);`,

		// Triggers for updated_at timestamps
		`CREATE TRIGGER IF NOT EXISTS update_post_timestamp 
		AFTER UPDATE ON posts
		BEGIN
			UPDATE posts SET updated_at = CURRENT_TIMESTAMP WHERE post_id = NEW.post_id;
		END;`,

		`CREATE TRIGGER IF NOT EXISTS update_comment_timestamp 
		AFTER UPDATE ON comments
		BEGIN
			UPDATE comments SET updated_at = CURRENT_TIMESTAMP WHERE comment_id = NEW.comment_id;
		END;`,
	}

	// Execute each table creation statement
	for _, stmt := range tableStatements {
		_, err = tx.Exec(stmt)
		if err != nil {
			return fmt.Errorf("failed to execute statement: %s: %v", stmt, err)
		}
	}

	// Commit transaction
	return tx.Commit()
}
