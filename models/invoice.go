package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	InvoiceStatusProForma = "Pro forma"
	InvoiceStatusFinal    = "Final"
	InvoiceStatusPaid     = "Paid"
	InvoiceStatusPastDue  = "Past Due"
)

// Invoice stores payment state and the Integration details copied at its most
// recent update. Its financial values are derived from monthly Stats.
type Invoice struct {
	model.Model

	ID                   int64        `json:"id"`
	ULID                 string       `json:"ulid" db:"ulid"`
	IntegrationID        int64        `json:"integration_id"`
	Month                string       `json:"month"`
	Status               string       `json:"status"`
	PaidAt               *time.Time   `json:"paid_at"`
	IntegrationName      string       `json:"integration_name"`
	IntegrationDateFrom  *time.Time   `json:"integration_date_from"`
	IntegrationDateTo    *time.Time   `json:"integration_date_to"`
	IntegrationActive    bool         `json:"integration_active"`
	IntegrationHoldValue float64      `json:"integration_hold_value"`
	StatsSnapshot        string       `json:"stats_snapshot" db:"stats_snapshot"`
	Integration          *Integration `json:"integration,omitzero" model:"belongs_to"`
	IntegrationHold      *Integration `json:"integration_hold,omitzero" model:"belongs_to,foreign_key=integration_id"`
	CreatedAt            time.Time    `json:"created_at"`
	UpdatedAt            time.Time    `json:"updated_at"`
}
