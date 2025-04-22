package routes

import (
	"database/sql"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/handlers"
	"platform.zone01.gr/git/ychaniot/forum/api/middleware"
	"platform.zone01.gr/git/ychaniot/forum/api/repositories"
	"platform.zone01.gr/git/ychaniot/forum/api/services"
	"platform.zone01.gr/git/ychaniot/forum/api/utils"
)

// SetupRoutes configures all routes for the application
func SetupRoutes(db *sql.DB) http.Handler {
	// Create repositories
	userRepo := repositories.NewUserRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	postRepo := repositories.NewPostRepository(db)
	commentRepo := repositories.NewCommentRepository(db)
	reactionRepo := repositories.NewReactionRepository(db)

	// Create services
	authService := services.NewAuthService(userRepo, sessionRepo)
	postService := services.NewPostService(postRepo, categoryRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	commentService := services.NewCommentService(commentRepo)
	reactionService := services.NewReactionService(reactionRepo)

	// Create middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Middleware for csrf token
	csrfMiddleware := middleware.NewCSRFMiddleware()
	// Create router (using standard net/http for simplicity)
	mux := http.NewServeMux()

	// Define auth routes - public
	mux.HandleFunc("/api/auth/register", handlers.RegisterUser(authService))
	mux.HandleFunc("/api/auth/login", handlers.LoginUser(authService))

	// Define category routes - public
	mux.HandleFunc("/api/categories", handlers.GetAllCategories(categoryService))

	// Define post routes - public
	mux.HandleFunc("/api/posts/all", handlers.GetAllPosts(postService))
	mux.HandleFunc("/api/posts/{post_id}", handlers.GetPostByID(postService))
	mux.HandleFunc("/api/categories/{category_id}/posts", handlers.GetPostsByCategory(postService))

	// Protected routes - require authentication

	// Logout user
	logoutHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.LogoutUser(authService)))
	mux.Handle("/api/auth/logout", logoutHandler)

	// Create new post
	createPostHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.CreatePost(postService)))
	mux.Handle("/api/posts", createPostHandler)

	// Create new comment
	createCommentHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.CreateComment(commentService)))
	mux.Handle("/api/posts/{post_id}/comment", createCommentHandler)

	// React to post
	postReactionHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.HandlePostReaction(reactionService)))
	mux.Handle("/api/posts/{post_id}/reactions/{reaction_type}", postReactionHandler)

	// React to comment
	commentReactionHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.HandleCommentReaction(reactionService)))
	mux.Handle("/api/comments/{comment_id}/reactions/{reaction_type}", commentReactionHandler)

	// Get user posts
	getUserPostsHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.GetUserPosts(postService)))
	mux.Handle("/api/user/posts", getUserPostsHandler)

	// Get user liked posts
	getUserLikedPostsHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.GetUserLikedPosts(postService)))
	mux.Handle("/api/user/liked-posts", getUserLikedPostsHandler)

	// Enpoint to check if user is authenticated
	authenticatedHandler := authMiddleware.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		utils.RespondWithSuccess(w, http.StatusOK, nil)
	}))
	mux.Handle("/api/auth/user", authenticatedHandler)

	// Apply the Authenticate middleware to all routes
	return csrfMiddleware.SetCSRFToken(
		csrfMiddleware.ProtectAgainstCSRF(
			authMiddleware.Authenticate(mux),
		),
	)
}
