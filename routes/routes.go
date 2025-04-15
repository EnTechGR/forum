package routes

import (
	"database/sql"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/handlers"
	"platform.zone01.gr/git/ychaniot/forum/middleware"
	"platform.zone01.gr/git/ychaniot/forum/repository"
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

	// Auth routes
	mux.HandleFunc("/api/auth/register", handlers.RegisterUser(authService))
	mux.HandleFunc("/api/auth/login", handlers.LoginUser(authService))
	mux.Handle("/api/auth/logout", authMiddleware.RequireAuth(http.HandlerFunc(handlers.LogoutUser(authService))))

	// Posts routes
	mux.HandleFunc("/api/posts", handlers.GetAllPosts(postService))
	//	mux.HandleFunc("/api/posts/", handlers.GetPostByID(postService))

	// Post creation (separate endpoint)
	mux.Handle("/api/posts/create", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostCreate(postService))))

	// Post update and delete (separate endpoints)
	mux.Handle("/api/posts/update/", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostUpdate(postService))))
	mux.Handle("/api/posts/delete/", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostDelete(postService))))

	// Categories routes
	mux.HandleFunc("/api/categories/", handlers.CategoryPosts(postService))

	// User posts routes (protected)
	// mux.Handle("/api/users/me/posts", authMiddleware.RequireAuth(http.HandlerFunc(handlers.UserPosts(postService))))
	// mux.Handle("/api/users/me/liked", authMiddleware.RequireAuth(http.HandlerFunc(handlers.LikedPosts(postService))))

	// Apply the Authenticate middleware to all routes
	return authMiddleware.Authenticate(mux)
}
