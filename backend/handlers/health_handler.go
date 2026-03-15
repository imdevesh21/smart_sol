// This file contains handler functions for health related API endpoints

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"watch-health-backend/database"
	"watch-health-backend/models"
)


// GetHealth handles GET /health
// Used to check if backend server is running
func GetHealth(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"message": "Health API running",
	})
}


// ReceiveHealthData handles POST /health-data
// It receives health metrics, stores them in PostgreSQL,
// generates alerts, and broadcasts updates to dashboards

func ReceiveHealthData(c *gin.Context) {

	var data models.HealthData

	// Parse JSON request body first
	if err := c.BindJSON(&data); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON",
		})

		return
	}

	// Insert health data into database
	query := `
	INSERT INTO health_data (user_id, heart_rate, steps, sleep_hours)
	VALUES ($1,$2,$3,$4)
	`

	_, err := database.DB.Exec(
		query,
		data.UserID,
		data.HeartRate,
		data.Steps,
		data.SleepHours,
	)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database insert failed",
		})

		return
	}

	// Generate health alerts
	if data.HeartRate > 120 {
		AddAlert("danger", "Heart rate dangerously high")
	}

	if data.SleepHours < 5 {
		AddAlert("warning", "Low sleep detected")
	}

	if data.Steps < 2000 {
		AddAlert("info", "Low daily activity")
	}

	// Broadcast new data to WebSocket clients
	for client := range clients {

		err := client.WriteJSON(data)

		if err != nil {
			client.Close()
			delete(clients, client)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "Health data stored successfully",
	})
}


// GetHealthData handles GET /health-data
// Retrieves stored health records from PostgreSQL

func GetHealthData(c *gin.Context) {

	query := `
	SELECT user_id, heart_rate, steps, sleep_hours, created_at
	FROM health_data
	ORDER BY created_at DESC
	`

	rows, err := database.DB.Query(query)

	if err != nil {

		c.JSON(500, gin.H{
			"error": "Failed to fetch health data",
		})

		return
	}

	defer rows.Close()

	results := []models.HealthData{}

	for rows.Next() {

		var record models.HealthData

		err := rows.Scan(
			&record.UserID,
			&record.HeartRate,
			&record.Steps,
			&record.SleepHours,
			&record.CreatedAt,
		)

		if err != nil {
			continue
		}

		results = append(results, record)
	}

	c.JSON(200, results)
}
