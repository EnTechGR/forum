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

	// Apply authentication middleware
	var handler http.Handler = authMiddleware.Authenticate(mux)

	// Auth routes
	mux.HandleFunc("/api/auth/register", handlers.RegisterUser(authService))
	mux.HandleFunc("/api/auth/login", handlers.LoginUser(authService))
	mux.Handle("/api/auth/logout", authMiddleware.RequireAuth(http.HandlerFunc(handlers.LogoutUser(authService))))

	// Category routes
	mux.HandleFunc("/api/categories", handlers.GetAllCategories(categoryService))
	mux.HandleFunc("/api/categories/{id}", handlers.GetCategoryByID(categoryService))

	// Posts routes
	mux.HandleFunc("/api/posts", handlers.GetAllPosts(postService))
	// TODO: Implement GetPostByID handler
	// mux.HandleFunc("/api/posts/{id}", handlers.GetPostByID(postService))
	mux.Handle("/api/posts/create", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostCreate(postService))))
	mux.Handle("/api/posts/{id}/update", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostUpdate(postService))))
	mux.Handle("/api/posts/{id}/delete", authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostDelete(postService))))
	mux.HandleFunc("/api/categories/{id}/posts", handlers.CategoryPosts(postService))

	// Comment routes
	mux.HandleFunc("/api/posts/{id}/comments", handlers.GetPostComments(commentService))
	mux.Handle("/api/posts/{id}/comments", authMiddleware.RequireAuth(http.HandlerFunc(handlers.CreateComment(commentService))))
	mux.Handle("/api/comments/{id}", authMiddleware.RequireAuth(http.HandlerFunc(handlers.UpdateComment(commentService))))
	mux.Handle("/api/comments/{id}", authMiddleware.RequireAuth(http.HandlerFunc(handlers.DeleteComment(commentService))))

	// Reaction routes
	// Use the method provided by reactionService instead of non-existent handler functions
	mux.HandleFunc("/api/posts/{id}/reactions", reactionService.GetPostReactions())
	mux.Handle("/api/posts/{id}/reactions", authMiddleware.RequireAuth(http.HandlerFunc(reactionService.HandlePostReaction())))
	mux.HandleFunc("/api/comments/{id}/reactions", reactionService.GetCommentReactions())
	mux.Handle("/api/comments/{id}/reactions", authMiddleware.RequireAuth(http.HandlerFunc(reactionService.HandleCommentReaction())))

	

	return handler
}
