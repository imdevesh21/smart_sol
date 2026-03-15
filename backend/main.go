// Main entry point of backend server
// Initializes database, enables CORS, and registers API routes

package main

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"

	"watch-health-backend/database"
	"watch-health-backend/routes"
)

func main() {

	// Connect to PostgreSQL
	database.ConnectDB()

	router := gin.Default()

	// Enable CORS so React frontend can call this API
	router.Use(cors.Default())

	// Register routes
	routes.HealthRoutes(router)

	// Start server
	router.Run(":8080")
}
