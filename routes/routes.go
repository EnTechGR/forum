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
	commentRepo := repository.NewCommentRepository(db)
	reactionRepo := repository.NewReactionRepository(db)

	// Create services
	authService := handlers.NewAuthService(userRepo, sessionRepo)
	postService := handlers.NewPostService(postRepo, categoryRepo, commentRepo)
	categoryService := handlers.NewCategoryService(categoryRepo)
	commentService := handlers.NewCommentService(commentRepo, postRepo)
	reactionService := handlers.NewReactionService(reactionRepo)

	// Create middleware
	authMiddleware := middleware.NewAuthMiddleware(sessionRepo, userRepo)

	// Create router
	mux := http.NewServeMux()

	// Serve static files
	fileServer := http.FileServer(http.Dir("./static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	// Use simple index handler for homepage
	mux.HandleFunc("/", handlers.IndexHandler())
	// Auth routes
	mux.HandleFunc("POST /api/auth/register", handlers.RegisterUser(authService))
	mux.HandleFunc("POST /api/auth/login", handlers.LoginUser(authService))
	mux.Handle("POST /api/auth/logout", authMiddleware.RequireAuth(http.HandlerFunc(handlers.LogoutUser(authService))))

	// Category routes
	mux.HandleFunc("GET /api/categories", handlers.GetAllCategories(categoryService))
	mux.HandleFunc("GET /api/categories/{id}", handlers.GetCategoryByID(categoryService))

	// Posts routes
	mux.HandleFunc("GET /api/posts", handlers.GetAllPosts(postService))
	mux.HandleFunc("GET /api/posts/{id}", handlers.GetPostByID(postService))
	mux.Handle("POST /api/posts/create", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostCreate(postService))))
	mux.Handle("PUT /api/posts/{id}/update", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostUpdate(postService))))
	mux.Handle("DELETE /api/posts/{id}/delete", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostDelete(postService))))
	mux.HandleFunc("GET /api/categories/{id}/posts", handlers.CategoryPosts(postService))

	// User-specific post routes
	mux.Handle("GET /api/user/posts", authMiddleware.RequireAuth(http.HandlerFunc(handlers.GetUserPosts(postService))))
	mux.Handle("GET /api/user/liked-posts", authMiddleware.RequireAuth(http.HandlerFunc(handlers.GetLikedPosts(postService))))

	// Comment routes
	mux.HandleFunc("GET /api/posts/{id}/comments", handlers.GetPostComments(commentService))
	mux.Handle("POST /api/posts/{id}/comments", authMiddleware.RequireAuth(http.HandlerFunc(handlers.CreateComment(commentService))))
	mux.Handle("PUT /api/comments/{id}", authMiddleware.RequireAuth(http.HandlerFunc(handlers.UpdateComment(commentService))))
	mux.Handle("DELETE /api/comments/{id}", authMiddleware.RequireAuth(http.HandlerFunc(handlers.DeleteComment(commentService))))

	// Reaction routes - all require authentication
	mux.Handle("GET /api/posts/{id}/reactions", handlers.GetPostReactions(reactionService))
	mux.Handle("POST /api/posts/{id}/reactions", authMiddleware.RequireAuth(http.HandlerFunc(handlers.HandlePostReaction(reactionService))))
	mux.Handle("GET /api/comments/{id}/reactions", authMiddleware.RequireAuth(http.HandlerFunc(handlers.GetCommentReactions(reactionService))))
	mux.Handle("POST /api/comments/{id}/reactions", authMiddleware.RequireAuth(http.HandlerFunc(handlers.HandleCommentReaction(reactionService))))

	return authMiddleware.Authenticate(mux)
}
