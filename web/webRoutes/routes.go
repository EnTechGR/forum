package webroutes

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/web/client"
	"platform.zone01.gr/git/ychaniot/forum/web/handlers"
	"platform.zone01.gr/git/ychaniot/forum/web/middleware"
)

func SetUpWebRoutes() http.Handler {
	mux := http.NewServeMux()

	// Create clients
	authClient := client.NewAuthClient()
	categoryClient := client.NewCategoryClient()
	postClient := client.NewPostClient()
	commentClient := client.NewCommentClient()
	reactionClient := client.NewReactionClient()

	// create middleware
	authMiddleware := middleware.NewAuthMiddleware(authClient)

	// Serve static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// public routes
	mux.HandleFunc("/", handlers.HomePage(categoryClient, postClient))
	mux.HandleFunc("/login", handlers.Login(authClient))
	mux.HandleFunc("/register", handlers.Register(authClient))
	mux.HandleFunc("/posts/{post_id}", handlers.GetPost(postClient))
	mux.HandleFunc("/categories/{category_id}/posts", handlers.GetPostByCategory(postClient, categoryClient))

	// protected routes
	logoutHandler := authMiddleware.RequireAuth(handlers.Logout(authClient))
	mux.HandleFunc("/logout", logoutHandler)

	createPostHandler := authMiddleware.RequireAuth(handlers.CreatePost(postClient, categoryClient))
	mux.HandleFunc("/create-post", createPostHandler)

	createCommentHandler := authMiddleware.RequireAuth(handlers.CreateComment(commentClient))
	mux.HandleFunc("/posts/{post_id}/comment", createCommentHandler)

	profileHandler := authMiddleware.RequireAuth(handlers.ProfilePage(postClient))
	mux.HandleFunc("/profile", profileHandler)

	userPostsHandler := authMiddleware.RequireAuth(handlers.GetUserPosts(postClient))
	mux.HandleFunc("/profile/my-posts", userPostsHandler)

	userLikedPosts := authMiddleware.RequireAuth(handlers.GetLikedPosts(postClient))
	mux.HandleFunc("/profile/liked-posts", userLikedPosts)

	postReaction := authMiddleware.RequireAuth(handlers.PostReactionHandler(reactionClient))
	mux.HandleFunc("/posts/{post_id}/reactions/{reaction_type}", postReaction)

	commentReaction := authMiddleware.RequireAuth(handlers.CommentReactionHandler(reactionClient))
	mux.HandleFunc("/comments/{comment_id}/reactions/{reaction_type}", commentReaction)

	// Wrap all routes with middleware:
	// 1. First apply authentication to detect logged-in status
	// 2. Then apply CSRF protection
	return authMiddleware.Authenticate(
		authMiddleware.CSRFMiddleware(mux),
	)
}
