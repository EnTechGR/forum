# Database Schema Documentation

## Overview
The forum application uses SQLite as its database engine, with a relational schema designed to support user accounts, content management, and social interactions.

![database](database.png)

## Tables

### User Tables

#### `user`
Stores basic user profile information.
- `user_id` (TEXT): Primary key, UUID format
- `username` (TEXT): Unique user identifier, displayed publicly
  - Constraints: 3-15 characters, alphanumeric + underscores only
- `email` (TEXT): Unique email address for the user
- `created_at` (TIMESTAMP): When the user account was created

#### `user_auth`
Stores authentication information separate from profile data.
- `user_id` (TEXT): Primary key, references user.user_id
- `password_hash` (TEXT): Bcrypt-hashed password
  - Constraint: Exactly 60 characters (bcrypt format)

#### `sessions`
Manages user login sessions.
- `user_id` (TEXT): Primary key, references user.user_id
- `session_id` (TEXT): Unique session identifier stored in cookies
- `ip_address` (TEXT): Client IP address for security tracking
- `created_at` (TIMESTAMP): When the session was created
- `expires_at` (TIMESTAMP): When the session expires

### Content Tables

#### `categories`
Defines forum categories for organizing posts.
- `category_id` (TEXT): Primary key, UUID format
- `category_number` (INTEGER): Unique sequential number for ordering
- `category_name` (TEXT): Unique category name

#### `posts`
Stores user-created posts.
- `post_id` (TEXT): Primary key, UUID format
- `user_id` (TEXT): Creator of the post, references user.user_id
- `content` (TEXT): Post content
- `created_at` (TIMESTAMP): When the post was created
- `updated_at` (TIMESTAMP): When the post was last edited, nullable

#### `post_categories`
Junction table for the many-to-many relationship between posts and categories.
- `post_id` (TEXT): References posts.post_id
- `category_id` (TEXT): References categories.category_id
- Primary key: Composite (post_id, category_id)

#### `comments`
Stores user comments on posts.
- `comment_id` (TEXT): Primary key, UUID format
- `post_id` (TEXT): References posts.post_id
- `user_id` (TEXT): Creator of the comment, references user.user_id
- `content` (TEXT): Comment content
- `created_at` (TIMESTAMP): When the comment was created
- `updated_at` (TIMESTAMP): When the comment was last edited, nullable

#### `reactions`
Tracks user reactions (likes/dislikes) to posts and comments.
- `reaction_id` (TEXT): Primary key, UUID format
- `user_id` (TEXT): User who created the reaction, references user.user_id
- `reaction_type` (INTEGER): 1 for like, 2 for dislike
- `comment_id` (TEXT): References comments.comment_id, nullable
- `post_id` (TEXT): References posts.post_id, nullable
- `created_at` (TIMESTAMP): When the reaction was created
- Constraint: Either post_id OR comment_id must be non-null, but not both

## Key Relationships

1. **User → Posts, Comments, Reactions**: One-to-many relationships where a user can create multiple posts, comments, and reactions.

2. **Post → Comments**: One-to-many relationship where a post can have multiple comments.

3. **Post ↔ Categories**: Many-to-many relationship through the post_categories junction table, allowing posts to belong to multiple categories.

4. **Post/Comment → Reactions**: One-to-many relationships where posts and comments can receive multiple reactions from different users.

## Cascade Behaviors

- When a user is deleted, all their posts, comments, reactions, and sessions are automatically deleted (ON DELETE CASCADE).
- When a post is deleted, all its comments and reactions are automatically deleted.
- When a comment is deleted, all its reactions are automatically deleted.

## Data Integrity Features

- **UUID Primary Keys**: All primary keys use UUIDs stored as TEXT for better security and distribution.
- **Foreign Key Constraints**: Enforces referential integrity between related tables.
- **Unique Constraints**: Prevents duplicate usernames, emails, categories, and sessions.
- **Check Constraints**: Ensures data validity (username format, password hash length, etc.).
- **Timestamp Tracking**: Automatic creation timestamps and optional update timestamps.

## Indexes

The database includes several indexes to optimize query performance:

- `idx_posts_user_id`: Indexes posts by user_id for faster retrieval of a user's posts
- `idx_comments_post_id`: Indexes comments by post_id for faster loading of comments on a post
- `idx_comments_user_id`: Indexes comments by user_id for faster retrieval of a user's comments
- `idx_reactions_user_id`: Indexes reactions by user_id
- `idx_reactions_post_id`: Indexes reactions by post_id
- `idx_reactions_comment_id`: Indexes reactions by comment_id
- `idx_sessions_session_id`: Indexes sessions by session_id for faster authentication
- `idx_reactions_user_post`: Unique index on (user_id, post_id) when post_id is not null
- `idx_reactions_user_comment`: Unique index on (user_id, comment_id) when comment_id is not null

The last two indexes ensure that a user can only have one reaction per post and one reaction per comment.

## Notes for Developers

- The schema uses SQLite-specific features like `GLOB` for pattern matching in constraints.
- The reactions table uses a check constraint to implement a polymorphic relationship, allowing reactions to be associated with either posts or comments, but not both.
- User authentication data is stored separately from profile data for better security.
- Posts can belong to multiple categories through the many-to-many relationship.
- The database automatically populates with default categories during initialization.