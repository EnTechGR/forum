<<<<<<< HEAD
Forum Web Application with Go and SQLite
This project implements a simple forum/social media application backend using Go with SQLite, based on the database schema shown in the diagram.
Database Schema
The application implements the following tables:

users - Forum users
sessions - User authentication sessions
posts - User-created content posts
comments - Comments on posts
categories - Categories for organizing posts
post_categories - Junction table for posts and categories
post_reactions - User reactions to posts
comment_reactions - User reactions to comments

Features

RESTful API for CRUD operations on all entities
Relationship management between entities
Session handling
Reaction system for posts and comments
Category management for posts

Getting Started
Prerequisites

Go (1.16 or higher)
SQLite3

Installation

Clone the repository
Install dependencies:

Copygo get github.com/mattn/go-sqlite3
go get github.com/gorilla/mux
Running the Application
Copygo run main.go
The server will start on port 8080.
API Endpoints
Users

GET /api/users - Get all users
GET /api/users/{id} - Get user by ID
POST /api/users - Create a new user

Posts

GET /api/posts - Get all posts
POST /api/posts - Create a new post

Comments

GET /api/posts/{postId}/comments - Get all comments for a post
POST /api/posts/{postId}/comments - Add a comment to a post

Categories

GET /api/categories - Get all categories

Reactions

POST /api/posts/{postId}/reactions - Add or update a reaction to a post

Database Structure
The application initializes an SQLite database with the schema specified in the diagram, with appropriate foreign key constraints to maintain data integrity.
Sample Data
The application includes seed data to help with testing:

2 users
2 categories
2 posts
2 comments
Sample reactions

Future Improvements

Authentication middleware
User password hashing
Input validation
Pagination for large result sets
Post and comment editing
Enhanced category management
Advanced search functionality
=======
[dbDiagram](https://dbdiagram.io/)

```bash
Table USER_PROFILES {
    user_id integer [primary key]
    username string [unique]
    display_name string
    email string [unique]
    created_at datetime
    updated_at datetime
}

Table USER_AUTH {
    user_id integer [primary key]
    password_hash string
    is_active boolean
    last_login datetime
    password_changed_at datetime
    Note: "USER_PROFILES ||--|| USER_AUTH : belongs_to"
}

Table POSTS {
    post_id integer [primary key]
    user_id integer
    title string
    content text
    created_at datetime
    updated_at datetime
    Note: "USER_PROFILES ||--o{ POSTS : creates"
}

Table COMMENTS {
    comment_id integer [primary key]
    post_id integer
    user_id integer
    content text
    created_at datetime
    updated_at datetime
    Note: "USER_PROFILES ||--o{ COMMENTS : writes"
}

Table CATEGORIES {
    category_id integer [primary key]
    name string [unique]
    description string
}

Table POST_CATEGORIES {
    post_id integer
    category_id integer
    Note: "POST_CATEGORIES }o--|| POSTS : links\nPOST_CATEGORIES }o--|| CATEGORIES : links"
}

Table REACTIONS {
    reaction_id integer [primary key]
    user_id integer
    entity_type string
    entity_id integer
    reaction_type integer
    created_at datetime
    Note: "USER_PROFILES ||--o{ REACTIONS : gives\nCOMMENTS ||--o{ REACTIONS : receives\nPOSTS ||--o{ REACTIONS : receives"
}

Table SESSIONS {
    session_id string [primary key]
    user_id integer
    token_hash string
    ip_address string
    user_agent string
    created_at datetime
    expires_at datetime
    Note: "USER_AUTH ||--o{ SESSIONS : has"
}

Ref: USER_AUTH.user_id > USER_PROFILES.user_id
Ref: POSTS.user_id > USER_PROFILES.user_id
Ref: COMMENTS.user_id > USER_PROFILES.user_id
Ref: COMMENTS.post_id > POSTS.post_id
Ref: REACTIONS.user_id > USER_PROFILES.user_id
Ref: REACTIONS.entity_id > POSTS.post_id
Ref: POST_CATEGORIES.post_id > POSTS.post_id
Ref: POST_CATEGORIES.category_id > CATEGORIES.category_id
Ref: SESSIONS.user_id > USER_PROFILES.user_id

```
[diagram](DOCS/forum.pdf)
>>>>>>> development
