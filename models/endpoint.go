package models

import "time"

// Endpoint belongs to exactly one Integration.
type Endpoint struct {
	ID            int64     `json:"id"`
	IntegrationID int64     `json:"integration_id"`
	Name          string    `json:"name"`
	URL           string    `json:"url"`
	Active        bool      `json:"active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
