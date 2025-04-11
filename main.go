package main

import (
	"fmt"
	"log"
	"net/http"

	"forum/config"
	"forum/database"
	"forum/routes"
	"forum/utils"
)

const DB_PATH = "./database/forum.db"

func main() {
	// Load environment variables from .env file
	err := utils.LoadEnv(".env")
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
	serverAddr := fmt.Sprintf("%s:%s", config.Config.Server.Host, config.Config.Server.Port)
	fmt.Printf("Server is running on %s\n", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, handler))
}
