# Forum API Documentation

This document provides comprehensive information about the Forum API endpoints, request/response formats, and authentication requirements.

## API Response Format

All API responses follow a standardized format:

```json
{
  "success": true|false,
  "data": {...},     // Present only in successful responses
  "error": "message" // Present only in error responses
}
```

- `success`: Boolean indicating whether the request was successful
- `data`: Object containing the response data (only present in successful responses)
- `error`: String containing error message (only present in error responses)



## Authentication

Many endpoints require authentication. To authenticate, include the session cookie received after login.

## API Routes

### Authentication Routes

| Method | Endpoint            | Description                | Auth Required |
|--------|---------------------|----------------------------|---------------|
| POST   | /api/auth/register  | Register a new user        | No            | !!! check !!!
| POST   | /api/auth/login     | Login and get a session    | No            | !!! check !!!
| POST   | /api/auth/logout    | Logout and delete session  | Yes           | !!! check !!! 

### Posts Routes

| Method | Endpoint            | Description                                | Auth Required |
|--------|---------------------|--------------------------------------------|---------------|
| GET    | /api/posts          | Get all posts                              | No            |  !!! check !!!
| GET    | /api/posts/:id      | Get a specific post                        | No            |  !!! check !!!
| POST   | /api/posts/create   | Create a new post                          | Yes           |  !!! check !!! 
| PUT    | /api/posts/:id      | Update a post                              | Yes           |
| DELETE | /api/posts/:id      | Delete a post                              | Yes           |
| GET    | /api/users/:id/posts| Get all posts created by a specific user   | Yes           |

### Comments Routes

| Method | Endpoint                 | Description                      | Auth Required |
|--------|--------------------------|----------------------------------|---------------|
| GET    | /api/posts/:id/comments  | Get all comments for a post      | No            |
| GET    | /api/comments/:id        | Get a specific comment           | No            |
| GET    | /api/comments            | Get comments (with filtering)    | No            |
| POST   | /api/posts/:id/comments  | Add a comment to a post          | Yes           |
| PUT    | /api/comments/:id        | Update a comment                 | Yes           |
| DELETE | /api/comments/:id        | Delete a comment                 | Yes           |

### Categories Routes
    
| Method | Endpoint                 | Description                | Auth Required |
|--------|--------------------------|----------------------------|---------------|
| GET    | /api/categories          | Get all categories         | No            |
| GET    | /api/categories/:id      | Get a specific category    | No            |
| GET    | /api/categories/:id/posts| Get posts in a category    | No            |

### Reactions Routes

| Method | Endpoint                    | Description                   | Auth Required |
|--------|-----------------------------|-------------------------------|---------------|
| POST   | /api/posts/:id/reactions    | Like/dislike a post           | Yes           |
| POST   | /api/comments/:id/reactions | Like/dislike a comment        | Yes           |
| GET    | /api/posts/:id/reactions    | Get reactions for a post      | No            |
| GET    | /api/comments/:id/reactions | Get reactions for a comment   | No            |
| GET    | /api/reactions              | Get reactions (with filtering)| No            |
| DELETE | /api/posts/:id/reactions    | Remove reaction from post     | Yes           |
| DELETE | /api/comments/:id/reactions | Remove reaction from comment  | Yes           |

### User Routes

| Method | Endpoint      | Description            vv| Auth Required |
|--------|---------------|--------------------------|---------------|
| GET    | /api/users/me | Get current user profile | Yes           |

### Additional Endpoints

| Method | Endpoint      | Description            | Auth Required |
|--------|---------------|------------------------|---------------|
| GET    | /api/search   | Search posts and comments | No        |
| GET    | /api/stats    | Get forum statistics      | No        |

## Helper Functions

The API uses standardized response functions:

```go
// RespondWithError sends a standardized error response
func RespondWithError(w http.ResponseWriter, status int, message string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(models.APIResponse{
        Success: false,
        Error:   message,
    })
}

// RespondWithJSON sends a standardized success response
func RespondWithJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(models.APIResponse{
        Success: true,
        Data:    data,
    })
}
```

These functions ensure consistent response formatting across all API endpoints.