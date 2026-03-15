// HealthRoutes registers health related API endpoints
// These routes map HTTP requests to handler functions

package routes

import (
	"github.com/gin-gonic/gin"
	"watch-health-backend/handlers"
)

func HealthRoutes(router *gin.Engine) {

	router.GET("/health", handlers.GetHealth)

	router.POST("/health-data", handlers.ReceiveHealthData)

	// Endpoint to fetch stored health data
	router.GET("/health-data", handlers.GetHealthData)

	router.GET("/ws", handlers.WebSocketHandler)

	router.GET("/alerts", handlers.GetAlerts)
}
