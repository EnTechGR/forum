package main

import (
	"fmt"
	"log"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/api/database"
	"platform.zone01.gr/git/ychaniot/forum/api/routes"
	"platform.zone01.gr/git/ychaniot/forum/config"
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

	// Setup routes
	handler := routes.SetupRoutes(db)

	// Start the server using configuration
	serverAddr := fmt.Sprintf("%s:%s", config.Config.ApiServerHost, config.Config.ApiServerPort)
	fmt.Printf("Server is running on %s\n", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, handler))
}
