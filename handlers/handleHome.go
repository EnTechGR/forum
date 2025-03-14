package handlers

import (
	"fmt"
	"forum/middleware"
	"forum/models"
	"log"
	"net/http"
	"text/template"
)

var Templates = template.Must(template.ParseGlob("templates/*.html"))

// HomeHandler handles requests to the home page ("/")
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Check if the requested URL path is "/" (the home page)
	if r.URL.Path != "/" {
		// If not, return a 404 Not Found response with an error message
		RenderErrorTemplate(w, http.StatusNotFound, "Page Not Found")
		return
	}

	// Log all cookies for debugging
	fmt.Printf("Cookies in request:")
	for _, c := range r.Cookies() {
		log.Printf("  %s: %s", c.Name, c.Value)
	}

	user := middleware.GetCurrentUser(r)
	// debugging
	fmt.Println(user)

	// Prepare data to pass to the template
	data := struct {
		User *models.User
	}{
		User: user,
	}

	// Render the "index.html" template with the prepared data
	err := Templates.ExecuteTemplate(w, "index.html", data)
	// If there's an error rendering the template, return a 500 Internal Server Error response
	if err != nil {
		RenderErrorTemplate(w, http.StatusInternalServerError, "could not execute template")
		return
	}
}
