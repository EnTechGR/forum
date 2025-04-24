package main

import (
	"fmt"
	"log"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/internal/web/webroutes"
)

func main() {
	// Load environment variables from .env file
	err := config.LoadEnv(".env")
	if err != nil {
		log.Fatal(err)
	}

	// Load configuration
	config.LoadConfig()

	// Setup web routes
	webHandler := webroutes.SetUpWebRoutes()

	// Start the web server
	webServerAddr := fmt.Sprintf("%s:%s", config.Config.WebServerHost, config.Config.WebServerPort)
	fmt.Printf("Web server is running on %s\n", webServerAddr)
	log.Fatal(http.ListenAndServe(webServerAddr, webHandler))
}
