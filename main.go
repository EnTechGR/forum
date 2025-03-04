package main

import (
	"log"

	"gitea.com/ychaniot/forum/database"
)

func main() {

	// initialize DB
	db, err := database.InitDB("forum.db")
	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	defer db.Close()

}
