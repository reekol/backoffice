package models

import (
	"time"

	"go.laravel.com/model"
)

// Invoice stores the payment state for one integration and billing month.
// Its financial values are derived from the integration's monthly Stats.
type Invoice struct {
	model.Model

	ID            int64        `json:"id"`
	ULID          string       `json:"ulid" db:"ulid"`
	IntegrationID int64        `json:"integration_id"`
	Month         string       `json:"month"`
	PaidAt        *time.Time   `json:"paid_at"`
	Integration   *Integration `json:"integration,omitzero" model:"belongs_to"`
	Stats         []Stats      `json:"stats,omitzero" model:"has_many"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}
