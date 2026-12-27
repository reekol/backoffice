package models

import "time"

// Stats stores a named numeric metric at a specific time.
type Stats struct {
	ID    int64     `json:"id"`
	Name  string    `json:"name"`
	Value float64   `json:"value"`
	Time  time.Time `json:"time"`
}
