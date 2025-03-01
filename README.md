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