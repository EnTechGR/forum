package main

import (
	"fmt"
	"log"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/database"
	"platform.zone01.gr/git/ychaniot/forum/api/routes"
	"platform.zone01.gr/git/ychaniot/forum/config"
	webroutes "platform.zone01.gr/git/ychaniot/forum/web/webRoutes"
)

func main() {
	// Load environment variables from .env file
	err := config.LoadEnv(".env")
	if err != nil {
		log.Fatal(err)
	}

	// Load configuration
	config.LoadConfig()

	// Initialize database
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Start web server in a goroutine
	go func() {
		// Setup web routes
		webHandler := webroutes.SetUpWebRoutes()
		// Start the web server
		webServerAddr := fmt.Sprintf("%s:%s", config.Config.WebServerHost, config.Config.WebServerPort)
		fmt.Printf("Web server is running on %s\n", webServerAddr)
		log.Fatal(http.ListenAndServe(webServerAddr, webHandler))
	}()

	// Setup routes
	apiHandler := routes.SetupRoutes(db)

	// Start the server using configuration
	serverAddr := fmt.Sprintf("%s:%s", config.Config.ApiServerHost, config.Config.ApiServerPort)
	fmt.Printf("Server is running on %s\n", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, apiHandler))
}
