package models

import "time"

// Currency is a current ISO 4217 currency or fund entry published by SIX.
type Currency struct {
	ID            int64     `json:"id"`
	Entity        string    `json:"entity"`
	Name          string    `json:"name"`
	AlphabeticCode string   `json:"alphabetic_code"`
	NumericCode   string    `json:"numeric_code"`
	MinorUnit     string    `json:"minor_unit"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
