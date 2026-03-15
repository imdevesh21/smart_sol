// HealthData represents health metrics stored in the database

package models

type HealthData struct {
	UserID     string  `json:"user_id"`
	HeartRate  int     `json:"heart_rate"`
	Steps      int     `json:"steps"`
	SleepHours float64 `json:"sleep_hours"`
	CreatedAt  string  `json:"created_at"`
}

