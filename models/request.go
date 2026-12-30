package models

import (
	"encoding/json"
	"time"
)

// Request is a captured API request stored by the requests endpoint.
type Request struct {
	ID                  int64        `json:"id" db:"id"`
	ULID                string       `json:"ulid" db:"ulid"`
	SessionULID         string       `json:"session_ulid" db:"session_ulid"`
	EngineULID          string       `json:"engine_ulid" db:"engine_ulid"`
	Type                string       `json:"type" db:"type"`
	Status              string       `json:"status" db:"status"`
	EngineID            string       `json:"engine_id" db:"engine_id"`
	EndpointID          *int64       `json:"endpoint_id,omitzero" db:"endpoint_id"`
	EndpointCRC32       string       `json:"endpoint_crc32" db:"endpoint_crc32"`
	EndpointAccessible  bool         `json:"endpoint_accessible" db:"endpoint_accessible"`
	Endpoint             *Endpoint    `json:"endpoint,omitzero" model:"belongs_to,foreign_key=endpoint_id"`
	IntegrationID        *int64       `json:"integration_id,omitzero" db:"integration_id"`
	Integration          *Integration `json:"integration,omitzero" model:"belongs_to"`
	JSON                 string       `json:"json" db:"json"`
	Headers              string       `json:"headers" db:"headers"`
	Timestamp            time.Time    `json:"timestamp" db:"timestamp"`
}

func (r Request) MarshalJSON() ([]byte, error) {
	var payload json.RawMessage
	if json.Valid([]byte(r.JSON)) {
		payload = json.RawMessage(r.JSON)
	} else {
		payload = json.RawMessage("null")
	}

	headers := map[string][]string{}
	_ = json.Unmarshal([]byte(r.Headers), &headers)
	if headers == nil {
		headers = map[string][]string{}
	}

	return json.Marshal(struct {
		ID                 int64               `json:"id"`
		ULID               string              `json:"ulid"`
		SessionULID        string              `json:"session_ulid"`
		EngineULID         string              `json:"engine_ulid"`
		EngineID           string              `json:"engine_id"`
		Type               string              `json:"type"`
		Status             string              `json:"status"`
		EndpointID         *int64              `json:"endpoint_id"`
		EndpointCRC32      string              `json:"endpoint_crc32"`
		EndpointAccessible bool                `json:"endpoint_accessible"`
		Endpoint           *Endpoint           `json:"endpoint,omitzero"`
		IntegrationID      *int64              `json:"integration_id"`
		Integration        *Integration        `json:"integration,omitzero"`
		JSON               json.RawMessage     `json:"json"`
		Headers            map[string][]string `json:"headers"`
		Timestamp          time.Time           `json:"timestamp"`
	}{
		ID: r.ID, ULID: r.ULID, SessionULID: r.SessionULID, EngineULID: r.EngineULID,
		EngineID: r.EngineID, Type: r.Type, Status: r.Status, EndpointID: r.EndpointID,
		EndpointCRC32: r.EndpointCRC32, EndpointAccessible: r.EndpointAccessible,
		Endpoint: r.Endpoint, IntegrationID: r.IntegrationID,
		Integration: r.Integration, JSON: payload, Headers: headers, Timestamp: r.Timestamp.UTC(),
	})
}
