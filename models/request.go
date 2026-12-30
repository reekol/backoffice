package models

import "time"

// Request is a captured API request stored by the requests endpoint.
type Request struct {
	ID            int64        `json:"id" db:"id"`
	ULID          string       `json:"ulid" db:"ulid"`
	SessionULID   string       `json:"session_ulid" db:"session_ulid"`
	EngineULID    string       `json:"engine_ulid" db:"engine_ulid"`
	Type          string       `json:"type" db:"type"`
	Status        string       `json:"status" db:"status"`
	EngineID      string       `json:"engine_id" db:"engine_id"`
	EndpointID    *int64       `json:"endpoint_id,omitzero" db:"endpoint_id"`
	EndpointCRC32 string       `json:"endpoint_crc32" db:"endpoint_crc32"`
	Endpoint      *Endpoint    `json:"endpoint,omitzero" model:"belongs_to,foreign_key=endpoint_id"`
	IntegrationID *int64       `json:"integration_id" db:"integration_id"`
	Integration   *Integration `json:"integration,omitzero" model:"belongs_to"`
	JSON          string       `json:"json" db:"json"`
	Headers       string       `json:"headers" db:"headers"`
	Timestamp     time.Time    `json:"timestamp" db:"timestamp"`
}
