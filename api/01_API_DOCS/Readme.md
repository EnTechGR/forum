# Forum API Documentation

## Table of Contents

1. [Introduction](#introduction)
2. [Getting Started](#getting-started)
3. [API Conventions](#api-conventions)
4. [Authentication](#authentication)
   - [Registration](#registration)
   - [Login](#login)
   - [Logout](#logout)
   - [Session Management](#session-management)
5. [Posts](#posts)
   - [Create Post](#create-post)
   - [Get All Posts](#get-all-posts)
   - [Get Post by ID](#get-post-by-id)
   - [Get Posts by Category](#get-posts-by-category)
   - [Get Current User's Posts](#get-current-users-posts)
   - [Get Posts Liked by Current User](#get-posts-liked-by-current-user)
6. [Comments](#comments)
   - [Create Comment](#create-comment)
7. [Categories](#categories)
   - [Get All Categories](#get-all-categories)
8. [Reactions](#reactions)
   - [React to Post](#react-to-post)
   - [React to Comment](#react-to-comment)
9. [Error Handling](#error-handling)
10. [Data Models](#data-models)
11. [Security Considerations](#security-considerations)
12. [Project Structure](#project-structure)
13. [Testing](#testing)
14. [Configuration](#configuration)

## Introduction

The Forum API is a RESTful web service built with Go (Golang) that provides backend functionality for a discussion forum. It supports user management, content creation, commenting, categorization, and social interactions via reactions (likes/dislikes).

The API follows a well-structured architecture with separate layers for models, repositories, services, and handlers, making it maintainable and extensible.

## Getting Started

### Base URL

All API requests should be sent to the base URL:

```
http://localhost:8080/api
```

### Prerequisites

- HTTP client (browser, curl, Postman, etc.)
- Ability to send and receive cookies (for authentication)

### Making Your First Request

Test if the API is running by fetching all categories:

```bash
curl -X GET http://localhost:8080/api/categories
```

## API Conventions

### Request Format

- For `GET` requests, parameters should be sent as query parameters
- For `POST`, `PUT`, and other methods, parameters should be sent as JSON in the request body with `Content-Type: application/json`

### Response Format

All API responses follow a consistent JSON format:

```json
{
  "success": true|false,
  "data": {...},  // Present on successful requests
  "error": "..."  // Present on failed requests
}
```

### HTTP Status Codes

The API uses standard HTTP status codes:

- `200 OK`: Request succeeded
- `201 Created`: Resource created successfully
- `400 Bad Request`: Invalid request parameters
- `401 Unauthorized`: Authentication required
- `403 Forbidden`: Permission denied
- `404 Not Found`: Resource not found
- `405 Method Not Allowed`: HTTP method not supported
- `500 Internal Server Error`: Server error

## Authentication

The API uses session-based authentication with cookies. To access protected endpoints, you must first register and then log in to obtain a session cookie.

### Registration

Creates a new user account.

```
POST /api/auth/register
```

**Request Body:**

```json
{
  "username": "testuser",
  "email": "test@example.com",
  "password": "Password123!"
}
```

**Username Requirements:**
- 3-15 characters long
- Alphanumeric characters and underscores only

**Password Requirements:**
- At least 8 characters long
- Must contain uppercase, lowercase, number, and special character

**Response (201 Created):**

```json
{
  "success": true,
  "data": {
    "id": "6f63fae2-0ff5-4fea-9e33-c43f05e2b3a1",
    "username": "testuser",
    "email": "test@example.com",
    "created_at": "2023-05-15T14:32:20Z"
  }
}
```

**Error Responses:**

- `400 Bad Request`: Invalid input data
- `409 Conflict`: Username or email already taken

### Login

Authenticates a user and creates a session.

```
POST /api/auth/login
```

**Request Body:**

```json
{
  "email": "test@example.com",
  "password": "Password123!"
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "data": {
    "user": {
      "id": "6f63fae2-0ff5-4fea-9e33-c43f05e2b3a1",
      "username": "testuser",
      "email": "test@example.com",
      "created_at": "2023-05-15T14:32:20Z"
    },
    "session_id": "7c841915-4055-48f7-a2a0-e89651af9f7a"
  }
}
```

This endpoint also sets a session cookie named `session_id` that should be included in subsequent requests.

**Error Responses:**

- `400 Bad Request`: Missing required fields
- `401 Unauthorized`: Invalid credentials

### Logout

Ends the current user session.

```
POST /api/auth/logout
```

**Headers:**
- Include the session cookie received during login

**Response (200 OK):**

```json
{
  "success": true
}
```

**Error Responses:**

- `401 Unauthorized`: Not authenticated

### Session Management

Sessions expire after 24 hours of inactivity. To maintain a session, simply continue using the API. Protected endpoints will automatically verify the session before processing requests.

## Posts

Posts are the main content type in the forum. Each post can belong to one or more categories and can receive comments and reactions.

### Create Post

Creates a new post. Requires authentication.

```
POST /api/posts
```

**Headers:**
- Include the session cookie received during login

**Request Body:**

```json
{
  "category_names": ["Golang", "Programming"],
  "content": "This is my post about Go programming"
}
```

**Response (201 Created):**

```json
{
  "success": true,
  "data": {
    "post_id": "8a7d1e9c-3b5f-4f2a-8c1d-6e7f9a0b5c3d",
    "username": "testuser",
    "categories": [
      {"category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d", "category_name": "Golang"},
      {"category_id": "2b3c4d5e-6f7a-8b9c-0d1e-2f3a4b5c6d7e", "category_name": "Programming"}
    ],
    "post_content": "This is my post about Go programming",
    "created_at": "2023-05-15T15:30:45Z",
    "updated_at": null,
    "likes": 2,
    "dislikes": 0,
    "comment_count": 1,
    "comments": [
      {
        "comment_id": "9b8c7d6e-5f4a-3b2c-1d0e-9f8a7b6c5d4e",
        "username": "anotheruser",
        "comment_content": "Great post about Go!",
        "created_at": "2023-05-15T16:42:30Z",
        "updated_at": null,
        "likes": 1,
        "dislikes": 0
      }
    ]
  }
}
```

**Content Requirements:**
- Minimum 5 characters
- Maximum 500 characters

**Error Responses:**

- `400 Bad Request`: Invalid request body or content validation failure
- `401 Unauthorized`: Not authenticated

### Get All Posts

Retrieves all posts in the forum.

```
GET /api/posts/all
```

**Response (200 OK):**

```json
{
  "success": true,
  "data": [
    {
      "post_id": "8a7d1e9c-3b5f-4f2a-8c1d-6e7f9a0b5c3d",
      "username": "testuser",
      "categories": [
        {"category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d", "category_name": "Golang"},
        {"category_id": "2b3c4d5e-6f7a-8b9c-0d1e-2f3a4b5c6d7e", "category_name": "Programming"}
      ],
      "post_content": "This is my post about Go programming",
      "created_at": "2023-05-15T15:30:45Z",
      "updated_at": null,
      "likes": 2,
      "dislikes": 0,
      "comments": 1
    },
    // Additional posts...
  ]
}
```

### Get Post by ID

Retrieves a single post with all its comments.

```
GET /api/posts/{post_id}
```

**Path Parameters:**
- `post_id`: The ID of the post to retrieve

**Response (200 OK):**

```json
{
  "success": true,
  "data": {
    "post_id": "8a7d1e9c-3b5f-4f2a-8c1d-6e7f9a0b5c3d",
    "username": "testuser",
    "categories": [
      {"category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d", "category_name": "Golang"},
      {"category_id": "2b3c4d5e-6f7a-8b9c-0d1e-2f3a4b5c6d7e", "category_name": "Programming"}
    ],
    "post_content": "This is my post about Go programming",
    "created_at": "2023-05-15T15:30:45Z",
    "updated_at": null,
    "likes": 2,
    "dislikes": 0,
    "comment_count": 1,
    "comments": [
      {
        "comment_id": "9b8c7d6e-5f4a-3b2c-1d0e-9f8a7b6c5d4e",
        "username": "anotheruser",
        "comment_content": "Great post about Go!",
        "created_at": "2023-05-15T16:42:30Z",
        "updated_at": null,
        "likes": 1,
        "dislikes": 0
      }
    ]
  }
}
```

**Error Responses:**

- `500 Internal Server Error`: Specific error message depending on what went wrong

### Get Posts by Category

Retrieves all posts in a specific category.

```
GET /api/categories/{category_id}/posts
```

**Path Parameters:**
- `category_id`: The ID of the category to filter by

**Response (200 OK):**

```json
{
  "success": true,
  "data": [
    {
      "post_id": "8a7d1e9c-3b5f-4f2a-8c1d-6e7f9a0b5c3d",
      "username": "testuser",
      "categories": [
        {"category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d", "category_name": "Golang"},
        {"category_id": "2b3c4d5e-6f7a-8b9c-0d1e-2f3a4b5c6d7e", "category_name": "Programming"}
      ],
      "post_content": "This is my post about Go programming",
      "created_at": "2023-05-15T15:30:45Z",
      "updated_at": null,
      "likes": 2,
      "dislikes": 0,
      "comments": 1
    },
    // Additional posts in the category...
  ]
}
```

**Error Responses:**

- `500 Internal Server Error`: Specific error message depending on what went wrong

### Get Current User's Posts

Retrieves all posts created by the currently authenticated user.

```
GET /api/my/posts
```

**Headers:**
- Include the session cookie received during login

**Response (200 OK):**

```json
{
  "success": true,
  "data": [
    {
      "post_id": "8a7d1e9c-3b5f-4f2a-8c1d-6e7f9a0b5c3d",
      "username": "testuser",
      "categories": [
        {"category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d", "category_name": "Golang"},
        {"category_id": "2b3c4d5e-6f7a-8b9c-0d1e-2f3a4b5c6d7e", "category_name": "Programming"}
      ],
      "post_content": "This is my post about Go programming",
      "created_at": "2023-05-15T15:30:45Z",
      "updated_at": null,
      "likes": 2,
      "dislikes": 0,
      "comments": 1
    },
    // Additional posts by the current user...
  ]
}
```

**Error Responses:**

- `401 Unauthorized`: Not authenticated
- `500 Internal Server Error`: Specific error message depending on what went wrong

### Get Posts Liked by Current User

Retrieves all posts that have been liked by the currently authenticated user.

```
GET /api/my/liked-posts
```

**Headers:**
- Include the session cookie received during login

**Response (200 OK):**

```json
{
  "success": true,
  "data": [
    {
      "post_id": "8a7d1e9c-3b5f-4f2a-8c1d-6e7f9a0b5c3d",
      "username": "anotheruser",
      "categories": [
        {"category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d", "category_name": "Golang"},
        {"category_id": "2b3c4d5e-6f7a-8b9c-0d1e-2f3a4b5c6d7e", "category_name": "Programming"}
      ],
      "post_content": "This is my post about Go programming",
      "created_at": "2023-05-15T15:30:45Z",
      "updated_at": null,
      "likes": 1,
      "dislikes": 0,
      "comments": 0
    },
    // Additional posts liked by the current user...
  ]
}
```

**Error Responses:**

- `401 Unauthorized`: Not authenticated
- `500 Internal Server Error`: Specific error message depending on what went wrong

## Comments

Comments allow users to respond to posts.

### Create Comment

Adds a new comment to a post. Requires authentication.

```
POST /api/posts/{post_id}/comment
```

**Path Parameters:**
- `post_id`: The ID of the post to comment on

**Headers:**
- Include the session cookie received during login

**Request Body:**

```json
{
  "content": "This is my comment on the post"
}
```

**Response (201 Created):**

```json
{
  "success": true,
  "data": {
    "comment_id": "9b8c7d6e-5f4a-3b2c-1d0e-9f8a7b6c5d4e",
    "username": "testuser",
    "comment_content": "This is my comment on the post",
    "created_at": "2023-05-15T16:42:30Z",
    "updated_at": null,
    "likes": 0,
    "dislikes": 0
  }
}
```

**Content Requirements:**
- Minimum 5 characters
- Maximum 500 characters

**Error Responses:**

- `400 Bad Request`: Invalid request body or content validation failure
- `401 Unauthorized`: Not authenticated
- `500 Internal Server Error`: Specific error message depending on what went wrong

## Categories

Categories are used to organize posts by topic.

### Get All Categories

Retrieves all available categories.

```
GET /api/categories
```

**Response (200 OK):**

```json
{
  "success": true,
  "data": [
    {
      "category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d",
      "category_name": "General Discussion"
    },
    {
      "category_id": "2b3c4d5e-6f7a-8b9c-0d1e-2f3a4b5c6d7e",
      "category_name": "Programming"
    },
    {
      "category_id": "3c4d5e6f-7a8b-9c0d-1e2f-3a4b5c6d7e8f",
      "category_name": "Golang"
    },
    // Additional categories...
  ]
}
```

## Reactions

Reactions allow users to express like or dislike for posts and comments.

### React to Post

Adds, removes, or changes a reaction to a post. Requires authentication.

```
POST /api/posts/{post_id}/reactions/{reaction_type}
```

**Path Parameters:**
- `post_id`: The ID of the post to react to
- `reaction_type`: Type of reaction (1 for like, 2 for dislike)

**Headers:**
- Include the session cookie received during login

**Response (200 OK):**

```json
{
  "success": true,
  "data": {
    "action": "added",  // "added", "removed", or "changed"
    "reaction_type": 1,
    "reaction": {
      "reaction_id": "a1b2c3d4-e5f6-7a8b-9c0d-1e2f3a4b5c6d",
      "user_id": "6f63fae2-0ff5-4fea-9e33-c43f05e2b3a1",
      "reaction_type": 1,
      "post_id": "8a7d1e9c-3b5f-4f2a-8c1d-6e7f9a0b5c3d",
      "comment_id": null,
      "created_at": "2023-05-15T17:20:15Z"
    }
  }
}
```

**Reaction Behavior:**
- If you call the same reaction endpoint again, it removes the reaction
- If you call a different reaction type on the same post, it switches from the old reaction to the new one
- If you have no existing reaction, it adds the new reaction

**Error Responses:**

- `400 Bad Request`: Invalid reaction type
- `401 Unauthorized`: Not authenticated
- `500 Internal Server Error`: Specific error message depending on what went wrong

### React to Comment

Adds, removes, or changes a reaction to a comment. Requires authentication.

```
POST /api/comments/{comment_id}/reactions/{reaction_type}
```

**Path Parameters:**
- `comment_id`: The ID of the comment to react to
- `reaction_type`: Type of reaction (1 for like, 2 for dislike)

**Headers:**
- Include the session cookie received during login

**Response (200 OK):**

```json
{
  "success": true,
  "data": {
    "action": "added",  // "added", "removed", or "changed"
    "reaction_type": 1,
    "reaction": {
      "reaction_id": "b2c3d4e5-f6a7-8b9c-0d1e-2f3a4b5c6d7e",
      "user_id": "6f63fae2-0ff5-4fea-9e33-c43f05e2b3a1",
      "reaction_type": 1,
      "post_id": null,
      "comment_id": "9b8c7d6e-5f4a-3b2c-1d0e-9f8a7b6c5d4e",
      "created_at": "2023-05-15T17:25:30Z"
    }
  }
}
```

**Reaction Behavior:**
- Same as post reactions: toggle on repeat calls, switch on different type

**Error Responses:**

- `400 Bad Request`: Invalid reaction type
- `401 Unauthorized`: Not authenticated
- `500 Internal Server Error`: Specific error message depending what went wrong

## Error Handling

The API returns detailed error messages to help diagnose issues. Common error scenarios include:

### Authentication Errors

- `Authentication required`: User must be logged in
- `Authentication failed`: Failed to authenticate user
- `Invalid credentials`: Incorrect email or password
- `Session expired`: Session has timed out

### User Management Errors

- `Username must be between 3 and 15 characters long`
- `Username can only contain alphanumeric characters and underscores`
- `Username is already taken`
- `Email is already taken`
- `Invalid email format`
- `Password must be at least 8 characters long`
- `Password must contain uppercase, lowercase, number, and special character`

### Content Errors

- `Content cannot be empty`
- `Content exceeds maximum length of 500 characters`
- `Content must be at least 5 characters long`
- `Category not found`

## Data Models

### User Model

```json
{
  "id": "6f63fae2-0ff5-4fea-9e33-c43f05e2b3a1",
  "username": "testuser",
  "email": "test@example.com",
  "created_at": "2023-05-15T14:32:20Z"
}
```

### Post Model

```json
{
  "post_id": "8a7d1e9c-3b5f-4f2a-8c1d-6e7f9a0b5c3d",
  "username": "testuser",
  "categories": [
    {"category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d", "category_name": "Golang"}
  ],
  "post_content": "This is my post about Go programming",
  "created_at": "2023-05-15T15:30:45Z",
  "updated_at": null,
  "likes": 2,
  "dislikes": 0,
  "comments": 1
}
```

### Single Post Model (PostByID)

```json
{

	"post_id": "2baa5758-2faf-482b-b3e0-8c684f7485d8",
	"username": "Ypatios",
	"categories": [
		{
			"category_id": "63234271-df84-4576-86f0-6a773ef2eb62",
			"category_name": "Golang"
		}
	],
	"post_content": "This is my first ever post",
	"created_at": "2025-04-05T01:21:42.075036337+03:00",
	"likes": 0,
	"dislikes": 0,
	"comments": [
		{
			"comment_id": "b9094e5f-f2aa-4bab-9b3b-eb827b073c59",
			"username": "Ypatios",
			"comment_content": "This is my first comment",
			"created_at": "2025-04-05T01:24:28.740923159+03:00",
			"likes": 0,
			"dislikes": 0
		}
        // More comments below
	]
}
```
### Comment Model

```json
{
  "comment_id": "9b8c7d6e-5f4a-3b2c-1d0e-9f8a7b6c5d4e",
  "username": "testuser",
  "comment_content": "This is my comment on the post",
  "created_at": "2023-05-15T16:42:30Z",
  "updated_at": null,
  "likes": 1,
  "dislikes": 0
}
```

### Category Model

```json
{
  "category_id": "1a2b3c4d-5e6f-7a8b-9c0d-1e2f3a4b5c6d",
  "category_name": "Golang"
}
```

## Security Considerations

### Password Requirements

Passwords must:
- Be at least 8 characters long
- Contain at least one uppercase letter
- Contain at least one lowercase letter
- Contain at least one number
- Contain at least one special character

### Cookie Security

Session cookies are sent with the following security flags:
- `HttpOnly`: Prevents JavaScript access to the cookie
- `Secure`: Only sent over HTTPS connections (when TLS is enabled)
- `SameSite=Strict`: Prevents the cookie from being sent in cross-site requests

### Content Sanitization

All user-generated content (posts, comments) is sanitized to prevent XSS attacks.

## Project Structure

```
forum/api/
├── database/          # Database initialization and schema
├── errors/            # Error definitions
├── handlers/          # HTTP request handlers
├── middleware/        # Request middleware
├── models/            # Data structures
├── repositories/      # Data access layer
├── routes/            # API route definitions
├── services/          # Business logic
└── utils/             # Utility functions
```

## Testing

The project includes comprehensive tests for repositories and utilities. To run tests:
```bash
go test ./api/...
```

## Configuration

The application can be configured through environment variables or an .env file:

- `SERVER_HOST` - Host to bind the server (default: localhost)
- `SERVER_PORT` - Port to bind the server (default: 8080)
- `DB_PATH` - Path to the SQLite database file (default: ./database/forum.db)

For complete configuration options, see forum/config.go