-- Users (identity only)
CREATE TABLE users (
    user_id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Authentication
CREATE TABLE user_auth (
    auth_id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL, -- Will store bcrypt hashed passwords
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
);

-- Sessions (for user authentication)
CREATE TABLE sessions (
    session_id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    expires_at DATETIME NOT NULL, -- You'll set an expiration time for cookies
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
);

-- Categories for posts
CREATE TABLE categories (
    category_id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

-- Insert some default categories
INSERT INTO categories (name) VALUES 
('General'),
('Technology'),
('Sports'),
('Entertainment');

-- Posts table
CREATE TABLE posts (
    post_id TEXT PRIMARY KEY,
    user_id TEXT,  -- Can be NULL for deleted users
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    is_deleted BOOLEAN DEFAULT 0,
    is_edited BOOLEAN DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE SET NULL
);

-- Post-Category relationship (many-to-many)
CREATE TABLE post_categories (
    post_id TEXT NOT NULL,
    category_id TEXT NOT NULL,
    PRIMARY KEY (post_id, category_id),
    FOREIGN KEY (post_id) REFERENCES posts (post_id),
    FOREIGN KEY (category_id) REFERENCES categories (category_id)
);

-- Comments table (separate from posts)
CREATE TABLE comments (
    comment_id TEXT PRIMARY KEY,
    post_id TEXT NOT NULL,
    user_id TEXT,  -- Can be NULL for deleted users
    content TEXT NOT NULL,
    is_deleted BOOLEAN DEFAULT 0,
    is_edited BOOLEAN DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (post_id) REFERENCES posts (post_id),
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE SET NULL
);

-- Reaction types
CREATE TABLE reaction_types (
    type_id INTEGER PRIMARY KEY
);

-- Insert basic reaction types
INSERT INTO reaction_types (type_id) VALUES (1); -- like
INSERT INTO reaction_types (type_id) VALUES (2); -- dislike

-- Unified reactions table with content_type discriminator
CREATE TABLE reactions (
    reaction_id TEXT PRIMARY KEY,
    content_type INTEGER NOT NULL, -- 1 for post, 2 for comment
    content_id TEXT NOT NULL,   -- post_id or comment_id depending on content_type
    user_id TEXT,  -- Can be NULL for deleted users
    type_id INTEGER NOT NULL,  -- 1 for like, 2 for dislike
    is_active BOOLEAN DEFAULT 1, -- Soft delete support (1 = active, 0 = removed)
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE SET NULL,
    FOREIGN KEY (type_id) REFERENCES reaction_types (type_id),
    UNIQUE(content_type, content_id, user_id) -- A user can only have one reaction per content item
);

-- Create indexes for better performance
CREATE INDEX idx_posts_user_id ON posts (user_id);
CREATE INDEX idx_posts_created_at ON posts (created_at);

CREATE INDEX idx_comments_post_id ON comments (post_id);
CREATE INDEX idx_comments_user_id ON comments (user_id);
CREATE INDEX idx_comments_created_at ON comments (created_at);

CREATE INDEX idx_post_categories_category_id ON post_categories (category_id);

CREATE INDEX idx_reactions_content_id ON reactions (content_id);
CREATE INDEX idx_reactions_content_type ON reactions (content_type);
CREATE INDEX idx_reactions_user_id ON reactions (user_id);

-- Add triggers to update timestamps when content is edited
CREATE TRIGGER update_post_timestamp 
AFTER UPDATE ON posts
BEGIN
    UPDATE posts SET updated_at = CURRENT_TIMESTAMP WHERE post_id = NEW.post_id;
END;

CREATE TRIGGER update_comment_timestamp 
AFTER UPDATE ON comments
BEGIN
    UPDATE comments SET updated_at = CURRENT_TIMESTAMP WHERE comment_id = NEW.comment_id;
END;

CREATE INDEX idx_sessions_user_id ON sessions (user_id);
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);

CREATE INDEX idx_posts_is_deleted ON posts (is_deleted);
CREATE INDEX idx_posts_is_edited ON posts (is_edited);
CREATE INDEX idx_posts_updated_at ON posts (updated_at);

CREATE INDEX idx_comments_is_deleted ON comments (is_deleted);
CREATE INDEX idx_comments_is_edited ON comments (is_edited);
CREATE INDEX idx_comments_updated_at ON comments (updated_at);