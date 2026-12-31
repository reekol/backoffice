package models

import (
	"encoding/json"
	"testing"
)

func TestSettingMarshalJSONHidesSecretValue(t *testing.T) {
	setting := Setting{
		ID:       1,
		Name:     "API_KEY",
		Value:    "actual-secret",
		IsSecret: true,
	}

	data, err := json.Marshal(setting)
	if err != nil {
		t.Fatalf("marshal setting: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal setting JSON: %v", err)
	}

	if got["value"] != "" {
		t.Fatalf("expected serialized secret value to be empty, got %#v", got["value"])
	}
	if setting.Value != "actual-secret" {
		t.Fatalf("expected original setting value to remain unchanged, got %q", setting.Value)
	}
}

func TestSettingMarshalJSONKeepsNonSecretValue(t *testing.T) {
	setting := Setting{
		ID:       2,
		Name:     "APP_NAME",
		Value:    "Backoffice",
		IsSecret: false,
	}

	data, err := json.Marshal(setting)
	if err != nil {
		t.Fatalf("marshal setting: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal setting JSON: %v", err)
	}

	if got["value"] != "Backoffice" {
		t.Fatalf("expected non-secret value to be preserved, got %#v", got["value"])
	}
}
