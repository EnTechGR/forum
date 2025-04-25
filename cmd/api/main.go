package main

import (
	"fmt"
	"log"
	"net/http"

	"platform.zone01.gr/git/ychaniot/forum/config"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/database"
	"platform.zone01.gr/git/ychaniot/forum/internal/api/routes"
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

	// Setup API routes
	apiHandler := routes.SetupRoutes(db)

	// Start the API server using configuration
	serverAddr := fmt.Sprintf("%s:%s", config.Config.ApiServerHost, config.Config.ApiServerPort)
	fmt.Printf("API server is running on %s\n", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, apiHandler))
}
