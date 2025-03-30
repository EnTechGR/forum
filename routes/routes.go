package routes

import (
	"database/sql"
	"net/http"

	"forum/handlers"
	"forum/middleware"
	"forum/repository"
)

// SetupRoutes configures all routes for the application
func SetupRoutes(db *sql.DB) http.Handler {
	// Create repositories
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	postRepo := repository.NewPostRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)


	// Create services
	authService := handlers.NewAuthService(userRepo, sessionRepo)
	postHandler := handlers.NewPostHandler(postRepo)
	categoryHandler := handlers.NewCategoryHandler(categoryRepo)

	// Create middleware
	authMiddleware := middleware.NewAuthMiddleware(sessionRepo, userRepo)

	// Create router (using standard net/http for simplicity)
	mux := http.NewServeMux()

	// Define web routes
	mux.HandleFunc("/", handlers.HomeHandler)

	// Define auth routes - public
	mux.HandleFunc("/api/auth/register", handlers.RegisterUser(authService))
	mux.HandleFunc("/api/auth/login", handlers.LoginUser(authService))

	// Protected routes - require authentication
	logoutHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.LogoutUser(authService)))
	mux.Handle("/api/auth/logout", logoutHandler)

	// Post routes - with auth middleware for protected routes
	mux.Handle("/api/posts", authMiddleware.RequireAuth(http.HandlerFunc(postHandler.CreatePostHandler)))
	mux.HandleFunc("/api/posts/all", postHandler.GetPostsHandler) // Public route for viewing all posts
	mux.HandleFunc("/api/posts/category/", postHandler.GetPostsByCategoryHandler) // For filtering by category
	mux.HandleFunc("/api/posts/user/", postHandler.GetPostsByUserHandler) // For filtering by user
	mux.HandleFunc("/api/posts/", postHandler.GetPostByIDHandler) // For viewing a specific post
	
	mux.HandleFunc("/api/categories", categoryHandler.GetCategoriesHandler)
	// Apply the Authenticate middleware to all routes
	return mux
}
