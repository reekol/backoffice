package models

import (
	"time"

	"go.laravel.com/model"
)

// Integration represents an external integration and its credentials.
type Integration struct {
	model.Model

	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Secret    string    `json:"-"`
	DateFrom  time.Time `json:"date_from"`
	DateTo    time.Time `json:"date_to"`
	Active    bool      `json:"active"`
	Hold      float64   `json:"hold"`
	Endpoints []Endpoint `json:"endpoints,omitzero" model:"has_many"`
	Stats     []Stats    `json:"stats,omitzero" model:"has_many"`
	Invoices  []Invoice  `json:"invoices,omitzero" model:"has_many"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
