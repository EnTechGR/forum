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

	// Serve static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// public routes
	mux.HandleFunc("/", handlers.HomePage(categoryClient, postClient))
	mux.HandleFunc("/login", handlers.Login(authClient))
	mux.HandleFunc("/register", handlers.Register(authClient))
	mux.HandleFunc("/posts/{post_id}", handlers.GetPost(postClient))
	mux.HandleFunc("/categories/{category_id}/posts", handlers.GetPostByCategory(postClient, categoryClient))

	// protected routes
	mux.HandleFunc("/logout", middleware.RequireAuth(handlers.Logout(authClient)))
	mux.HandleFunc("/create-post", middleware.RequireAuth(handlers.CreatePost(postClient, categoryClient)))
	mux.HandleFunc("/posts/{post_id}/comment", middleware.RequireAuth(handlers.CreateComment(commentClient)))
	mux.HandleFunc("/profile", middleware.RequireAuth(handlers.ProfilePage(postClient)))
	mux.HandleFunc("/profile/my-posts", middleware.RequireAuth(handlers.GetUserPosts(postClient)))
	mux.HandleFunc("/profile/liked-posts", middleware.RequireAuth(handlers.GetLikedPosts(postClient)))
	mux.HandleFunc("/posts/{post_id}/reactions/{reaction_type}", middleware.RequireAuth(handlers.PostReactionHandler(reactionClient)))
	mux.HandleFunc("/comments/{comment_id}/reactions/{reaction_type}", middleware.RequireAuth(handlers.CommentReactionHandler(reactionClient)))

	return mux
}
