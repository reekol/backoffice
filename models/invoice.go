package models

import "time"

// Invoice is one integration's monthly invoice. Financial values are always
// calculated from Stats; this record stores only identity and payment state.
type Invoice struct {
	ID            int64        `json:"id"`
	IntegrationID int64        `json:"integration_id" db:"integration_id"`
	Month         string       `json:"month"`
	PaidAt        *time.Time   `json:"paid_at" db:"paid_at"`
	Integration   *Integration `json:"integration,omitzero" model:"belongs_to"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

func (Invoice) TableName() string { return "invoice_payments" }
