package main

import (
	"fmt"
	"log"
	"net/http"

	"realtimeforum/internals/database"
	"realtimeforum/internals/handlers"
)

func main() {
	// Initialize database
	// Initialize database
	database.InitializeDatabase()

	fmt.Println("Server running on http://localhost:8081")

	// Setup routes (μέχρι τώρα, αυτό μάλλον κάνει http.HandleFunc κτλ)
	handlers.SetupRoutes()

	// Start server
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
