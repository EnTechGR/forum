package webRoutes

import (
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/web/handlers"
	"platform.zone01.gr/git/ychaniot/forum/web/middleware"
)

func SetUpWebRoutes() http.Handler {
	mux := http.NewServeMux()

	// Serve static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// public routes
	mux.HandleFunc("/", handlers.HomePage)
	mux.HandleFunc("/login", handlers.Login)
	mux.HandleFunc("/register", handlers.Register)
	mux.HandleFunc("/posts/{post_id}", handlers.GetPost)

	// protected routes
	mux.HandleFunc("/logout", middleware.RequireAuth(handlers.Logout))

	return mux
}
