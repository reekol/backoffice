package models

import (
	"encoding/json"
	"time"
)

// Setting stores an application setting as a name/value pair.
type Setting struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Value     string    `json:"value"`
	IsSecret  bool      `json:"is_secret"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// MarshalJSON redacts the value of secret settings during JSON serialization.
// IsSecret is evaluated per record, so non-secret settings retain their values.
func (s Setting) MarshalJSON() ([]byte, error) {
	type serializedSetting Setting

	if s.IsSecret {
		s.Value = ""
	}

	return json.Marshal(serializedSetting(s))
}
