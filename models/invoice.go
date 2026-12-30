package models

import "time"

// Invoice stores a monthly invoice's identity and payment state.
// Financial values are calculated from the related monthly Stats records.
type Invoice struct {
	ID            int64        `json:"id"`
	IntegrationID int64        `json:"integration_id" db:"integration_id"`
	Month         string       `json:"month"`
	Status        string       `json:"status"`
	PaidAt        *time.Time   `json:"paid_at" db:"paid_at"`
	Integration   *Integration `json:"integration,omitzero" model:"belongs_to"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

func (Invoice) TableName() string { return "invoice_payments" }
