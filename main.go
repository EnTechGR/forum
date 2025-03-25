package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"

	"forum/database"
	"forum/routes"
	"forum/utils"
)

const DB_PATH = "./database/forum.db"

func main() {

	// flag to initialize the db seperately before running the server
	runDB := flag.Bool("db", false, "Initialize the database before starting the server.")
	flag.Parse()

	if *runDB {
		log.Println("Initializing database...")
		// Initialize database
		db, err := database.InitDB()
		if err != nil {
			log.Fatalf("Failed to initialize database: %v", err)
		}
		log.Println("Database ready. You can now run the program.")
		defer db.Close()
		return
	}

	// if there is no -db flag, we need to check if database exists
	if _, err := os.Stat(DB_PATH); os.IsNotExist(err) {
		log.Fatal("Database does not exists. Run with -db flag first to initialize.")
	}

	// if exists, connect to the database
	db, err := database.Connect()
	if err != nil {
		log.Fatal("Failed to connect to database.")
	}
	log.Println("Connected to database successfully.")
	defer db.Close()

	// Load environment variables from .env file
	err = utils.LoadEnv(".env")
	if err != nil {
		log.Fatal(err)
	}

	// Fetch SERVER_URL from environment variable
	serverUrl := os.Getenv("SERVER_URL")
	if serverUrl == "" {
		log.Fatal("SERVER_URL environment variable is not set")
	}

	// Parse the SERVER_URL to get the host
	parsedUrl, err := url.Parse(serverUrl)
	if err != nil {
		log.Fatalf("Invalid SERVER_URL: %v", err)
	}

	// Ensure the host is correctly formatted (including port if necessary)
	host := parsedUrl.Host
	if host == "" {
		// If the host part is empty, default to localhost:8080
		fmt.Println("Revert to default")
		host = "localhost:8080"

	}

	// Setup routes
	handler := routes.SetupRoutes(db)

	// Start the server and log any fatal errors
	fmt.Printf("Server is running on %s\n", host)
	log.Fatal(http.ListenAndServe(host, handler))
}
