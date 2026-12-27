package models

import "time"

// Request is a captured API request stored by the requests endpoint.
type Request struct {
	ID             int64     `json:"id"`
	ULID           string    `json:"ulid"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
	EngineID       string    `json:"engine_id"`
	EndpointCRC32  uint32    `json:"endpoint_crc32"`
	JSON           string    `json:"json"`
	Headers        string    `json:"headers"`
	Timestamp      time.Time `json:"timestamp"`
}
