package webroutes

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/internal/web/client"
	"platform.zone01.gr/git/ychaniot/forum/internal/web/handlers"
	"platform.zone01.gr/git/ychaniot/forum/internal/web/middleware"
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
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("internal/web/static"))))

	// public routes
	mux.HandleFunc("/", handlers.HomePage(categoryClient, postClient))
	mux.HandleFunc("/login", handlers.Login(authClient))
	mux.HandleFunc("/register", handlers.Register(authClient))
	mux.HandleFunc("/posts/{post_id}", handlers.GetPost(postClient))
	mux.HandleFunc("/categories/{category_id}/posts", handlers.GetPostByCategory(postClient, categoryClient))

	// protected routes
	logoutHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.Logout(authClient)))
	mux.Handle("/logout", logoutHandler)

	createPostHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.CreatePost(postClient, categoryClient)))
	mux.Handle("/create-post", createPostHandler)

	createCommentHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.CreateComment(commentClient)))
	mux.Handle("/posts/{post_id}/comment", createCommentHandler)

	profileHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.ProfilePage(postClient)))
	mux.Handle("/profile", profileHandler)

	userPostsHandler := authMiddleware.RequireAuth(http.HandlerFunc(handlers.GetUserPosts(postClient)))
	mux.Handle("/profile/my-posts", userPostsHandler)

	userLikedPosts := authMiddleware.RequireAuth(http.HandlerFunc(handlers.GetLikedPosts(postClient)))
	mux.Handle("/profile/liked-posts", userLikedPosts)

	postReaction := authMiddleware.RequireAuth(http.HandlerFunc(handlers.PostReactionHandler(reactionClient)))
	mux.Handle("/posts/{post_id}/reactions/{reaction_type}", postReaction)

	commentReaction := authMiddleware.RequireAuth(http.HandlerFunc(handlers.CommentReactionHandler(reactionClient)))
	mux.Handle("/comments/{comment_id}/reactions/{reaction_type}", commentReaction)

	return authMiddleware.Authenticate(mux)
}
