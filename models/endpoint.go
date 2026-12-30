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

// IsAccessible reports whether the endpoint and its integration are active
// and the current time falls within the integration's configured date range.
// The Integration relation must be loaded before calling this method.
func (e Endpoint) IsAccessible() bool {
	return e.IsAccessibleAt(time.Now())
}

// IsAccessibleAt reports whether the endpoint and its integration are active
// at the supplied time. The Integration relation must be loaded before calling it.
func (e Endpoint) IsAccessibleAt(at time.Time) bool {
	if !e.Active || e.Integration == nil || !e.Integration.Active {
		return false
	}

	return !at.Before(e.Integration.DateFrom) && !at.After(e.Integration.DateTo)
}

// Creating keeps CRC32 derived from URL whenever an endpoint is inserted.
func (e *Endpoint) Creating(_ context.Context) error {
	e.CRC32 = endpointURLCRC32(e.URL)
	return nil
}

// Updating keeps CRC32 in sync and follows integration changes in captured requests.
func (e *Endpoint) Updating(ctx context.Context, values db.Values) error {
	url := e.URL
	if newURL, ok := values["url"].(string); ok {
		url = newURL
	}
	values["crc32"] = endpointURLCRC32(url)

	if integrationID, ok := values["integration_id"].(int64); ok && integrationID != e.IntegrationID {
		if _, err := db.Table("requests").
			WhereEq("endpoint_crc32", e.CRC32).
			Update(ctx, db.Values{"integration_id": integrationID}); err != nil {
			return err
		}
	}

	return nil
}

func endpointURLCRC32(url string) string {
	return fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(url)))
}
