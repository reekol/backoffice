package models

import "time"

// Request is a captured API request stored by the requests endpoint.
type Request struct {
	ID        int64     `json:"id"`
	ULID      string    `json:"ulid"`
	JSON      string    `json:"json"`
	Headers   string    `json:"headers"`
	Timestamp time.Time `json:"timestamp"`
}
