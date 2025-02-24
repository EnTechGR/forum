# SQLite and Relational Database Concepts

## Introduction to SQLite

SQLite is a self-contained, serverless, zero-configuration, transactional SQL database engine. Unlike most SQL databases, SQLite doesn't operate as a separate server process that applications communicate with. Instead, the SQLite library integrates directly with the application, making it an embedded database.

### Key Features of SQLite

- **Serverless**: No separate server process is required
- **Zero-configuration**: No setup or administration needed
- **Self-contained**: A single file contains the entire database
- **Cross-platform**: Works on virtually any device or operating system
- **Reliable**: ACID-compliant (Atomicity, Consistency, Isolation, Durability)
- **Compact**: The entire library with all features can be less than 600KB
- **Public Domain**: Free for any use (commercial or private)

### When to Use SQLite

SQLite is ideal for:
- Embedded applications
- Local/client storage in applications
- Prototyping and development
- Simple websites (like our forum with moderate traffic)
- Data analysis and file format
- Cache for enterprise data
- Internal or temporary databases

SQLite is not suitable for:
- High-volume websites with heavy write loads
- Very large datasets (multi-terabyte)
- High concurrency (many simultaneous writes)
- Applications requiring extensive client/server functionality

## Core Database Concepts

### Tables and Records

The fundamental structure in a relational database is the table:
- Tables store data in rows (records) and columns (fields)
- Each row represents one entity (e.g., a user, a post)
- Each column represents an attribute (e.g., username, email)

### Data Types in SQLite

SQLite uses a dynamic type system with the following storage classes:
- `INTEGER`: Signed integers
- `REAL`: Floating point values
- `TEXT`: Text strings
- `BLOB`: Binary large objects
- `NULL`: Null values

Unlike most SQL databases, SQLite uses "type affinity" rather than strict typing, which provides more flexibility but requires careful handling.

## Keys and Relationships

### Primary Keys (PK)

A primary key uniquely identifies each row in a table.

- Must be unique for each record
- Cannot be null
- Should not change over time
- Can be a single column or multiple columns (composite key)

In our forum schema, we use UUIDs as primary keys:
```sql
user_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16))))
```

**Benefits of UUIDs as Primary Keys:**
- Globally unique without coordination
- No information disclosure about record counts
- Better for distributed systems
- Prevent ID guessing in URLs

### Foreign Keys (FK)

A foreign key establishes a relationship between tables by referencing the primary key of another table.

Example from our schema:
```sql
user_id TEXT NOT NULL,
FOREIGN KEY (user_id) REFERENCES users (user_id)
```

Foreign keys maintain referential integrity by ensuring that referenced data exists.

### Indexes

Indexes are data structures that improve the speed of data retrieval operations on a database table:

```sql
CREATE INDEX idx_posts_user_id ON posts (user_id);
```

- Speeds up queries that filter, sort, or join on the indexed column(s)
- Comes with a cost of additional storage and slower writes
- Should be created on columns frequently used in WHERE clauses, JOIN conditions, and ORDER BY clauses

**When to use indexes:**
- Foreign key columns
- Columns used in frequent searches
- Columns used in sorting and grouping
- Columns used to enforce uniqueness

## Database Relationships

### One-to-One Relationships

One record in table A is related to exactly one record in table B.

Example: `users` and `user_auth`
- Each user has exactly one authentication record
- Each authentication record belongs to exactly one user

Implementation:
```sql
CREATE TABLE user_auth (
    auth_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    user_id TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
);
```

The `UNIQUE` constraint on `user_id` ensures the one-to-one relationship.

### One-to-Many Relationships

One record in table A can be related to many records in table B, but each record in B is related to only one record in A.

Example: `users` and `posts`
- One user can create many posts
- Each post is created by exactly one user

Implementation:
```sql
CREATE TABLE posts (
    post_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    user_id TEXT NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (user_id)
);
```

### Many-to-Many Relationships

Records in table A can be related to many records in table B, and vice versa.

Example: `posts` and `categories`
- Each post can belong to multiple categories
- Each category can contain multiple posts

Implementation requires a junction table:
```sql
CREATE TABLE post_categories (
    post_id TEXT NOT NULL,
    category_id TEXT NOT NULL,
    PRIMARY KEY (post_id, category_id),
    FOREIGN KEY (post_id) REFERENCES posts (post_id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories (category_id) ON DELETE CASCADE
);
```

The junction table has a composite primary key consisting of both foreign keys.

## Advanced Database Concepts

### Referential Actions (ON DELETE, ON UPDATE)

These clauses specify what happens when a referenced row is deleted or updated:

- `CASCADE`: Automatically delete or update related rows
- `RESTRICT`: Prevent deletion or update if related rows exist
- `SET NULL`: Set the foreign key to NULL
- `SET DEFAULT`: Set the foreign key to its default value
- `NO ACTION`: Similar to RESTRICT

Example from our schema:
```sql
FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
```

This means when a user is deleted, all related records (posts, comments, etc.) will be automatically deleted as well.

### Normalization

Normalization is the process of organizing database tables to minimize redundancy and dependency:

- First Normal Form (1NF): Eliminate duplicate columns, create separate tables for related data
- Second Normal Form (2NF): Meet 1NF requirements and remove partial dependencies
- Third Normal Form (3NF): Meet 2NF requirements and remove transitive dependencies

Our forum schema follows these principles by:
- Separating user identity from authentication data
- Using junction tables for many-to-many relationships
- Avoiding redundant data storage

### Constraints

Constraints enforce rules on data columns:

- `NOT NULL`: Column cannot contain NULL values
- `UNIQUE`: All values in the column must be different
- `PRIMARY KEY`: Combination of NOT NULL and UNIQUE
- `FOREIGN KEY`: Ensures referential integrity
- `CHECK`: Values must satisfy a specific condition
- `DEFAULT`: Specifies a default value

## Our Forum Schema Design

### Core Tables

1. **users**: Stores basic user identity information
2. **user_auth**: Stores authentication data separately for security
3. **posts**: Stores the main content created by users
4. **comments**: Stores responses to posts
5. **categories**: Stores available categories for posts
6. **reaction_types**: Stores the types of reactions (like, dislike)

### Relationship Tables

1. **post_categories**: Junction table for post-category many-to-many relationship
2. **post_reactions**: Stores reactions to posts
3. **comment_reactions**: Stores reactions to comments
4. **sessions**: Manages user login sessions

### Why This Schema for the Project

1. **Security Considerations**:
   - Authentication data is separated from user identity
   - Password hashing is explicitly supported
   - Session management for secure authentication

2. **Feature Requirements**:
   - Category system with many-to-many relationships
   - Like/dislike functionality for both posts and comments
   - Comment system for communication
   - Filtering capability by category and reaction

3. **Data Integrity**:
   - Foreign key constraints prevent orphaned records
   - ON DELETE CASCADE ensures clean deletion
   - Unique constraints prevent duplicate data

4. **Performance Optimization**:
   - Strategic indexes for common queries
   - Efficient category filtering design
   - Optimized reaction storage and counting

5. **Scalability and Maintenance**:
   - Normalized structure for easier updates
   - UUID usage for distributed capability
   - Clean separation of concerns for future feature additions


### Creating Our Database

```sql
-- Create database file (in SQLite this is just a file)
-- In code: sqlite3.connect("forum.db")
```

### Creating Tables (Example)

```sql
CREATE TABLE users (
    user_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Inserting Data (Example)

```sql
INSERT INTO users (username, email) VALUES ('john_doe', 'john@example.com');
```

### Querying Data (Example)

```sql
-- Get all posts in a specific category
SELECT p.* FROM posts p
JOIN post_categories pc ON p.post_id = pc.post_id
WHERE pc.category_id = 'some-category-id';

-- Get posts liked by a specific user
SELECT p.* FROM posts p
JOIN post_reactions pr ON p.post_id = pr.post_id
JOIN reaction_types rt ON pr.type_id = rt.type_id
WHERE pr.user_id = 'some-user-id' AND rt.name = 'like';
```

## Conclusion

Our SQLite database schema provides a solid foundation for the forum project:

- **Properly normalized** for data integrity and efficiency
- **Securely designed** with separation of authentication concerns
- **Feature-complete** supporting all project requirements
- **Performance-optimized** with appropriate indexes
- **Structured for growth** with clean entity relationships

The schema balances theoretical database design principles with practical implementation needs, resulting in a system that is both academically sound and functionally effective.


## Our relational database visualization

![database](database.png)


## Queries to create the database 

```sql

-- Users (identity only)
CREATE TABLE users (
    user_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Authentication
CREATE TABLE user_auth (
    auth_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    user_id TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL, -- Will store bcrypt hashed passwords
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
);

-- Sessions (for user authentication)
CREATE TABLE sessions (
    session_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    user_id TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    expires_at DATETIME NOT NULL, -- You'll set an expiration time for cookies
    FOREIGN KEY (user_id) REFERENCES users (user_id) ON DELETE CASCADE
);

-- Categories for posts (simplified with only name)
CREATE TABLE categories (
    category_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    name TEXT NOT NULL UNIQUE
);

-- Insert some default categories
INSERT INTO categories (name) VALUES 
('General'),
('Technology'),
('Sports'),
('Entertainment');

-- Posts
CREATE TABLE posts (
    post_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    user_id TEXT NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users (user_id)
);

-- Post-Category relationship (many-to-many)
CREATE TABLE post_categories (
    post_id TEXT NOT NULL,
    category_id TEXT NOT NULL,
    PRIMARY KEY (post_id, category_id),
    FOREIGN KEY (post_id) REFERENCES posts (post_id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories (category_id) ON DELETE CASCADE
);

-- Comments
CREATE TABLE comments (
    comment_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    post_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (post_id) REFERENCES posts (post_id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (user_id)
);

-- Reaction types
CREATE TABLE reaction_types (
    type_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    name TEXT NOT NULL UNIQUE
);

-- Insert the basic reaction types
INSERT INTO reaction_types (name) VALUES ('like');
INSERT INTO reaction_types (name) VALUES ('dislike');

-- Post reactions
CREATE TABLE post_reactions (
    reaction_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    post_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    type_id TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (post_id) REFERENCES posts (post_id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (user_id),
    FOREIGN KEY (type_id) REFERENCES reaction_types (type_id),
    UNIQUE(post_id, user_id) -- A user can only have one reaction per post (like OR dislike)
);

-- Comment reactions
CREATE TABLE comment_reactions (
    reaction_id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
    comment_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    type_id TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (comment_id) REFERENCES comments (comment_id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users (user_id),
    FOREIGN KEY (type_id) REFERENCES reaction_types (type_id),
    UNIQUE(comment_id, user_id) -- A user can only have one reaction per comment (like OR dislike)
);

-- Create indexes for better performance
CREATE INDEX idx_posts_user_id ON posts (user_id);
CREATE INDEX idx_comments_post_id ON comments (post_id);
CREATE INDEX idx_comments_user_id ON comments (user_id);
CREATE INDEX idx_post_categories_category_id ON post_categories (category_id);
CREATE INDEX idx_post_reactions_post_id ON post_reactions (post_id);
CREATE INDEX idx_post_reactions_user_id ON post_reactions (user_id);
CREATE INDEX idx_comment_reactions_comment_id ON comment_reactions (comment_id);
CREATE INDEX idx_comment_reactions_user_id ON comment_reactions (user_id);
CREATE INDEX idx_sessions_user_id ON sessions (user_id);
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);
```

users
- Core table storing essential user identity information
- Separated from authentication data for security best practices
- Minimal design with only the essential fields (username, email) for cleaner data structure

user_auth
- Isolates security-sensitive authentication data from user identity
- Enables secure password hashing with bcrypt as specified in requirements
- Makes password reset functionality easier to implement without modifying user profile

sessions
- Required explicitly by your project specifications for cookie-based authentication
- Manages user login state with expiration times
- Enforces the "one opened session per user" requirement

categories
- Supports the category system specified in your requirements
- Enables the filtering by category feature
- Simple design with just name, as requested

posts
- Central content type for a forum
- Connects users (authors) to their content
- Includes only essential fields for content storage

post_categories
- Junction table implementing the many-to-many relationship
- Allows posts to be associated with multiple categories (requirement)
- Enables efficient category-based filtering

comments
- Implements the required communication between users
- Connected to posts to maintain conversation structure
- Linked to users to track authorship

reaction_types
- Normalizes reaction options (like/dislike)
- Makes the system extensible if more reaction types are needed later
- Avoids hardcoding reaction types in the application

post_reactions
- Implements the like/dislike functionality for posts
- Tracks which users reacted to which posts
- Ensures users can only have one reaction per post (like OR dislike)

comment_reactions
- Mirrors post_reactions but for comments
- Implements the requirement that comments can also be liked/disliked
- Maintains consistency in how reactions are handled


Each table serves a specific purpose related to your requirements, maintains proper normalization, and follows database design best practices. The structure is optimized for the filtering requirements (by categories, created posts, liked posts) while maintaining data integrity and security.
