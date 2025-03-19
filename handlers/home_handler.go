package handlers

import (
	"fmt"
	"forum/middleware"
	"log"
	"net/http"
)

// HomeHandler handles requests to the home page ("/")
func HomeHandler(w http.ResponseWriter, r *http.Request) {

	// Log all cookies for debugging
	fmt.Printf("Cookies in request:")
	for _, c := range r.Cookies() {
		log.Printf("  %s: %s", c.Name, c.Value)
	}

	user := middleware.GetCurrentUser(r)

	if user == nil {
		fmt.Fprintln(w, "User is not logged in")
	} else {
		fmt.Fprintf(w, "Hello user %s", user.Username)
	}
}
