// Alert handler stores and returns health alerts

package handlers

import (
	"time"

	"github.com/gin-gonic/gin"
	"watch-health-backend/models"
)

var alerts []models.Alert

// GetAlerts returns all generated alerts
func GetAlerts(c *gin.Context) {

	c.JSON(200, alerts)

}

// AddAlert creates a new alert
func AddAlert(alertType string, message string) {

	alert := models.Alert{
		Type:    alertType,
		Message: message,
		Time:    time.Now().Format("15:04:05"),
	}

	alerts = append(alerts, alert)

}
