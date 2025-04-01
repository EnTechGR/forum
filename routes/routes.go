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
	postService := handlers.NewPostService(postRepo, categoryRepo)

	// Create middleware
	authMiddleware := middleware.NewAuthMiddleware(sessionRepo, userRepo)

	// Create router
	mux := http.NewServeMux()

	// Define web routes
	mux.HandleFunc("/", handlers.HomeHandler)

	// Auth routes
	mux.HandleFunc("/api/auth/register", handlers.RegisterUser(authService))
	mux.HandleFunc("/api/auth/login", handlers.LoginUser(authService))
	mux.Handle("/api/auth/logout", authMiddleware.RequireAuth(handlers.LogoutUser(authService)))

	// Public post routes (no auth required)
	mux.HandleFunc("/api/posts", handlers.GetAllPosts(postService))
	mux.HandleFunc("/api/posts/get/", handlers.GetPostByID(postService))
	mux.HandleFunc("/api/categories/", handlers.CategoryPosts(postService))

	// Protected post routes (auth required) - using the combined CRUD handler
	mux.Handle("/api/posts/crud/", authMiddleware.RequireAuth(handlers.PostCRUD(postService)))

	// User posts routes
	mux.Handle("/api/users/me/posts", authMiddleware.RequireAuth(handlers.UserPosts(postService)))
	mux.Handle("/api/users/me/liked", authMiddleware.RequireAuth(handlers.LikedPosts(postService)))

	// Apply the Authenticate middleware to all routes
	return authMiddleware.Authenticate(mux)
}
