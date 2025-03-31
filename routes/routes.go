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

	// Post routes - make post creation public by removing auth middleware
	mux.Handle("/api/posts", authMiddleware.RequireAuth(http.HandlerFunc(postHandler.CreatePostHandler))) // No longer protected
	mux.HandleFunc("/api/posts/all", postHandler.GetPostsHandler)
	mux.HandleFunc("/api/posts/category/", postHandler.GetPostsByCategoryHandler)
	mux.HandleFunc("/api/posts/user/", postHandler.GetPostsByUserHandler)
	mux.HandleFunc("/api/posts/", postHandler.GetPostByIDHandler)
	
	mux.HandleFunc("/api/categories", categoryHandler.GetCategoriesHandler)

	return authMiddleware.Authenticate(mux)
}