package gamecatalog

import (
	"context"
	"encoding/json"
	"image"
	"image/color"
	"strings"
	"net/http"
	"net/http/httptest"
	"testing"
)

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

func TestFetchGameLaunchURLResolvesRelativeURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"url": "/play/session-123"})
	}))
	defer server.Close()

	got, err := fetchGameLaunchURL(context.Background(), server.URL+"/demo")
	if err != nil {
		t.Fatalf("fetchGameLaunchURL returned error: %v", err)
	}
	want := server.URL + "/play/session-123"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestFetchGameLaunchURLRejectsInvalidEndpoint(t *testing.T) {
	if _, err := fetchGameLaunchURL(context.Background(), "file:///etc/passwd"); err == nil {
		t.Fatal("expected invalid endpoint error")
	}
}

func TestFetchGameLaunchURLRejectsInvalidResponseURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"url":"javascript:alert(1)"}`))
	}))
	defer server.Close()

	if _, err := fetchGameLaunchURL(context.Background(), server.URL); err == nil {
		t.Fatal("expected invalid launch URL error")
	}
}

func TestDominantThumbnailAccentUsesImagePalette(t *testing.T) {
    source := image.NewRGBA(image.Rect(0, 0, 32, 32))
    for y := 0; y < 32; y++ {
        for x := 0; x < 32; x++ {
            source.Set(x, y, color.RGBA{R: 240, G: 35, B: 25, A: 255})
        }
    }

    accent := dominantThumbnailAccent(source)
    if !strings.HasPrefix(accent, "hsl(7 ") {
        t.Fatalf("expected a red thumbnail accent, got %q", accent)
    }
}

func TestFetchThumbnailPaletteRejectsNonHTTPAndPrivateHosts(t *testing.T) {
    if _, err := fetchThumbnailPalette(context.Background(), "file:///etc/passwd"); err == nil {
        t.Fatal("expected non-HTTP thumbnail URL to be rejected")
    }
    if _, err := fetchThumbnailPalette(context.Background(), "http://127.0.0.1/image.png"); err == nil {
        t.Fatal("expected loopback thumbnail host to be rejected")
    }
}
