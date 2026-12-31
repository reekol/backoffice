package middleware

import "testing"

func TestStripSecretValuesOmitsOnlySecretValues(t *testing.T) {
	payload := map[string]any{
		"data": []any{
			map[string]any{"id": float64(1), "is_secret": true, "value": "do-not-leak"},
			map[string]any{"id": float64(2), "is_secret": false, "value": "public"},
		},
		"record": map[string]any{"id": float64(3), "is_secret": true, "value": "also-do-not-leak"},
	}

	if !stripSecretValues(payload) {
		t.Fatal("expected secret values to be removed")
	}

	rows := payload["data"].([]any)
	secret := rows[0].(map[string]any)
	if _, exists := secret["value"]; exists {
		t.Fatal("secret value field must be absent")
	}
	public := rows[1].(map[string]any)
	if got := public["value"]; got != "public" {
		t.Fatalf("public value = %v, want public", got)
	}
	record := payload["record"].(map[string]any)
	if _, exists := record["value"]; exists {
		t.Fatal("secret detail value field must be absent")
	}
}

func TestSettingsRecordID(t *testing.T) {
	for path, want := range map[string]int64{
		"/admin/api/r/settings/42": 42,
		"/admin/api/r/settings/42/edit": 42,
	} {
		got, ok := settingsRecordID(path)
		if !ok || got != want {
			t.Errorf("settingsRecordID(%q) = %d, %v; want %d, true", path, got, ok, want)
		}
	}
	if _, ok := settingsRecordID("/admin/api/r/settings"); ok {
		t.Fatal("collection route must not be treated as a record route")
	}
}

func TestIsSettingsPath(t *testing.T) {
	if !isSettingsPath("/admin/api/r/settings/42") {
		t.Fatal("expected Settings resource path to match")
	}
	if isSettingsPath("/admin/api/r/requests/42") {
		t.Fatal("non-Settings path must not match")
	}
}
