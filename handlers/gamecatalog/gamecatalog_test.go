package gamecatalog

import (
	"encoding/json"
	"testing"
)

func TestGameUsesLegacyCatalogJSONFields(t *testing.T) {
	entry := game{
		Name:                 "AlaskaTrails",
		Stars:                "★★★★★",
		Tags:                 []string{"popular"},
		Description:          "Casino Games",
		Badge:                "",
		Symbol:               "🎰",
		Colors:               cloneDefaultColors(),
		MarkerColorName:      "Amber",
		MarkerColor:          "#ffc45e",
		ID:                   "f3bPAkzu",
		ThumbnailURL:         "https://games.example/thumbnail.avif",
		CatalogHref:          "https://games.example/demoInteg",
		ConfigurationUIURL:   "https://games.example/games.html",
		BroadcastReceiverURL: "https://games.example/broadcastReceiver",
		DefaultThumbnailURL:  "/thumbnails/default.svg",
		RTP:                  "0.90055853",
		ConfigHeight:         "6",
		ConfigNumberOfReels:  "6",
	}

	encoded, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{
		"name", "stars", "tags", "descr", "badge", "symbol", "colors",
		"markerColorName", "markerColor", "id", "launch_url", "thumbnail_url",
		"catalog_href", "configuration_url", "configuration_ui_url",
		"broadcast_receiver_url", "default_thumbnail_url", "rtp",
		"config_height", "config_number_of_reels",
	} {
		if _, ok := fields[key]; !ok {
			t.Errorf("legacy catalog field %q is missing from %s", key, encoded)
		}
	}

	for _, key := range []string{"container_id", "labels", "configuration", "public_id"} {
		if _, ok := fields[key]; ok {
			t.Errorf("internal field %q must not be exposed", key)
		}
	}
}

func TestCloneDefaultColorsReturnsIndependentMap(t *testing.T) {
	first := cloneDefaultColors()
	first["--c1"] = "#000000"

	second := cloneDefaultColors()
	if second["--c1"] != "#315b2a" {
		t.Fatalf("default colors were mutated: %q", second["--c1"])
	}
}

func TestPositiveIntUsesFallbackForInvalidValues(t *testing.T) {
	for _, raw := range []string{"", "0", "-1", "invalid"} {
		if got := positiveInt(raw, 9); got != 9 {
			t.Errorf("positiveInt(%q) = %d, want 9", raw, got)
		}
	}
	if got := positiveInt("16", 9); got != 16 {
		t.Fatalf("positiveInt(16) = %d, want 16", got)
	}
}
