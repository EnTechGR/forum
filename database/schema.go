package database

// Schema creation statements
var SchemaStatements = []string{
	// Users table
	`CREATE TABLE users (
		user_id TEXT PRIMARY KEY,
		username TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,

	// Authentication table
	`CREATE TABLE user_auth (
		auth_id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
	)`,

	// Sessions table
	`CREATE TABLE sessions (
		session_id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		expires_at DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
	)`,

	// Categories table
	`CREATE TABLE categories (
		category_id TEXT PRIMARY KEY,
		name TEXT NOT NULL UNIQUE
	)`,

	// Posts table
	`CREATE TABLE posts (
		post_id TEXT PRIMARY KEY,
		user_id TEXT,
		content TEXT NOT NULL,
		is_deleted BOOLEAN DEFAULT 0,
		is_edited BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE SET NULL
	)`,

	// Post-category relationship
	`CREATE TABLE post_categories (
		post_id TEXT NOT NULL,
		category_id TEXT NOT NULL,
		PRIMARY KEY (post_id, category_id),
		FOREIGN KEY (post_id) REFERENCES posts (post_id),
		FOREIGN KEY (category_id) REFERENCES categories (category_id)
	)`,

	// Comments table
	`CREATE TABLE comments (
		comment_id TEXT PRIMARY KEY,
		post_id TEXT NOT NULL,
		user_id TEXT,
		content TEXT NOT NULL,
		is_deleted BOOLEAN DEFAULT 0,
		is_edited BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (post_id) REFERENCES posts (post_id),
		FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE SET NULL
	)`,

	// Reaction types
	`CREATE TABLE reaction_types (
		type_id INTEGER PRIMARY KEY
	)`,

	// Reactions table
	`CREATE TABLE reactions (
		reaction_id TEXT PRIMARY KEY,
		content_type INTEGER NOT NULL,
		content_id TEXT NOT NULL,
		user_id TEXT,
		type_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE SET NULL,
		FOREIGN KEY (type_id) REFERENCES reaction_types (type_id),
		UNIQUE(content_type, content_id, user_id, type_id)
	)`,

	// Triggers for updating timestamps
	`CREATE TRIGGER update_post_timestamp 
	AFTER UPDATE ON posts
	BEGIN
		UPDATE posts SET updated_at = CURRENT_TIMESTAMP WHERE post_id = NEW.post_id;
	END`,

	`CREATE TRIGGER update_comment_timestamp 
	AFTER UPDATE ON comments
	BEGIN
		UPDATE comments SET updated_at = CURRENT_TIMESTAMP WHERE comment_id = NEW.comment_id;
	END`,

	// Indexes for better performance
	`CREATE INDEX idx_sessions_user_id ON sessions (user_id)`,
	`CREATE INDEX idx_sessions_expires_at ON sessions (expires_at)`,
	`CREATE INDEX idx_posts_user_id ON posts (user_id)`,
	`CREATE INDEX idx_posts_is_deleted ON posts (is_deleted)`,
	`CREATE INDEX idx_posts_is_edited ON posts (is_edited)`,
	`CREATE INDEX idx_posts_updated_at ON posts (updated_at)`,
	`CREATE INDEX idx_comments_post_id ON comments (post_id)`,
	`CREATE INDEX idx_comments_user_id ON comments (user_id)`,
	`CREATE INDEX idx_comments_is_deleted ON comments (is_deleted)`,
	`CREATE INDEX idx_comments_is_edited ON comments (is_edited)`,
	`CREATE INDEX idx_comments_updated_at ON comments (updated_at)`,
	`CREATE INDEX idx_post_categories_category_id ON post_categories (category_id)`,
	`CREATE INDEX idx_reactions_content_id ON reactions (content_id)`,
	`CREATE INDEX idx_reactions_content_type ON reactions (content_type)`,
	`CREATE INDEX idx_reactions_user_id ON reactions (user_id)`,
}

// Default data statements
var DefaultDataStatements = []string{
	// Insert default reaction types
	`INSERT INTO reaction_types (type_id) VALUES (1)`, // like
	`INSERT INTO reaction_types (type_id) VALUES (2)`, // dislike

	// Insert default categories
	`INSERT INTO categories (category_id, name) VALUES ('cat1', 'General')`,
	`INSERT INTO categories (category_id, name) VALUES ('cat2', 'Technology')`,
	`INSERT INTO categories (category_id, name) VALUES ('cat3', 'Sports')`,
	`INSERT INTO categories (category_id, name) VALUES ('cat4', 'Entertainment')`,
}
