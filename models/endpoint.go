package models

import (
	"context"
	"fmt"
	"hash/crc32"
	"time"

	"go.laravel.com/db"
)

// Endpoint belongs to exactly one Integration.
type Endpoint struct {
	ID            int64        `json:"id"`
	IntegrationID int64        `json:"integration_id"`
	Integration   *Integration `json:"integration,omitzero" model:"belongs_to"`
	Name          string       `json:"name"`
	URL           string       `json:"url"`
	CRC32         string       `json:"crc32"`
	Active        bool         `json:"active"`
	Requests      []Request    `json:"requests,omitzero" model:"has_many,foreign_key=endpoint_crc32,local_key=crc32"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// Creating keeps CRC32 derived from URL whenever an endpoint is inserted.
func (e *Endpoint) Creating(_ context.Context) error {
	e.CRC32 = endpointURLCRC32(e.URL)
	return nil
}

// Updating keeps CRC32 in sync even when a caller changes URL or submits CRC32 directly.
func (e *Endpoint) Updating(_ context.Context, values db.Values) error {
	url := e.URL
	if newURL, ok := values["url"].(string); ok {
		url = newURL
	}
	values["crc32"] = endpointURLCRC32(url)
	return nil
}

func endpointURLCRC32(url string) string {
	return fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(url)))
}
