package gamecatalog

import "testing"

func TestGameCatalogLaunchURL(t *testing.T) {
	tests := []struct {
		name    string
		publicID string
		want    string
	}{
		{name: "public ID", publicID: "aB12xYz9", want: "/g:aB12xYz9"},
		{name: "missing public ID", publicID: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gameCatalogLaunchURL(tt.publicID); got != tt.want {
				t.Fatalf("gameCatalogLaunchURL(%q) = %q, want %q", tt.publicID, got, tt.want)
			}
		})
	}
}
