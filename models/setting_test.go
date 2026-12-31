package models

import (
	"encoding/json"
	"testing"
)

func TestSettingMarshalJSONRedactsOnlySecretValues(t *testing.T) {
	settings := []Setting{
		{Name: "public", Value: "visible", IsSecret: false},
		{Name: "private", Value: "hidden", IsSecret: true},
	}

	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatalf("marshal settings: %v", err)
	}

	var got []map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal settings: %v", err)
	}

	if got[0]["value"] != "visible" {
		t.Errorf("non-secret value = %v, want %q", got[0]["value"], "visible")
	}
	if got[1]["value"] != "" {
		t.Errorf("secret value = %v, want empty string", got[1]["value"])
	}
	if got[0]["is_secret"] != false || got[1]["is_secret"] != true {
		t.Errorf("is_secret flags were not preserved: %#v", got)
	}
}
