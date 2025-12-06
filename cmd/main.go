package main

import (
	"log"
	"notes_app/config"
	"notes_app/database"
	"notes_app/routes"
	"notes_app/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// Application entry point
	r := gin.Default()

	// Load environment variables
	config.LoadEnv()

	// Connect to the database
	database.Connect()
	// Initialize routes
	routes.InitRoutes(r)

	utils.Init()

	port := config.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting at port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
