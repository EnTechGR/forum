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
	categoryRepo := repository.NewCategoryRepository(db)
	postRepo := repository.NewPostRepository(db)
	commentRepo := repository.NewCommentRepository(db)

	// Create services
	authService := handlers.NewAuthService(userRepo, sessionRepo)
	postService := handlers.NewPostService(postRepo, categoryRepo)
	categoryService := handlers.NewCategoryService(categoryRepo)
	commentService := handlers.NewCommentService(commentRepo, postRepo)

	// Create middleware
	authMiddleware := middleware.NewAuthMiddleware(sessionRepo, userRepo)

	// Create router (using standard net/http for simplicity)
	mux := http.NewServeMux()

	// Define web routes
	mux.HandleFunc("/", handlers.HomeHandler)

	// Define auth routes - public
	mux.HandleFunc("/api/auth/register", handlers.RegisterUser(authService))
	mux.HandleFunc("/api/auth/login", handlers.LoginUser(authService))

	// Define category routes - public
	mux.HandleFunc("/api/categories", handlers.GetAllCategories(categoryService))

	// Define post routes - public
	mux.HandleFunc("/api/posts", handlers.GetAllPosts(postService))
	mux.HandleFunc("/api/posts/{id}", handlers.GetPostByID(postService))
	mux.HandleFunc("/api/posts-category/{categoryID}", handlers.GetPostsByCategory(postService))

	// Protected routes - require authentication
	logoutHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.LogoutUser(authService)))
	mux.Handle("/api/auth/logout", logoutHandler)

	createPostHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.CreatePost(postService)))
	mux.Handle("/api/posts/create", createPostHandler)

	createCommentHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.CreateComment(commentService)))
	mux.Handle("/api/posts/{id}/comment", createCommentHandler)

	// Apply the Authenticate middleware to all routes
	return authMiddleware.Authenticate(mux)
}
