package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type HealthCheck struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Time     string `json:"time"`
}
