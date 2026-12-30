package models

import (
	"time"

	"go.laravel.com/model"
)

// Stats stores a named numeric metric at a specific time.
type Stats struct {
	model.Model

	ID            int64        `json:"id"`
	Name          string       `json:"name"`
	Value         float64      `json:"value"`
	Time          time.Time    `json:"time"`
	IntegrationID *int64       `json:"integration_id,omitzero" db:"integration_id"`
	InvoiceID     *int64       `json:"invoice_id,omitzero" db:"invoice_id"`
	Integration   *Integration `json:"integration,omitzero" model:"belongs_to"`
	Invoice       *Invoice     `json:"invoice,omitzero" model:"belongs_to"`
}
