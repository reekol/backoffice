package casino

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"go.laravel.com/web"
)

const (
	catalogURL = "https://casino.dev.seqr.link/api/catalog"
	casinoOrigin = "https://casino.dev.seqr.link"
)

var catalogClient = &http.Client{Timeout: 10 * time.Second}

type catalogResponse struct {
	Games []map[string]any `json:"games"`
	Total int `json:"total"`
	Page int `json:"page"`
	PageSize int `json:"page_size"`
	TotalPages int `json:"total_pages"`
}

func Catalog(r *web.Request) *web.Response {
	if r.Method != http.MethodGet {
		return web.Abort(http.StatusMethodNotAllowed)
	}

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, catalogURL+"?"+r.URL.RawQuery, nil)
	if err != nil {
		return web.Fail(err)
	}
	req.Header.Set("Accept", "application/json")

	upstream, err := catalogClient.Do(req)
	if err != nil {
		return web.JSON(map[string]string{"error": "The game catalog is temporarily unavailable"}).WithStatus(http.StatusBadGateway)
	}
	defer upstream.Body.Close()

	body, err := io.ReadAll(io.LimitReader(upstream.Body, 4<<20))
	if err != nil {
		return web.JSON(map[string]string{"error": "Unable to read the game catalog response"}).WithStatus(http.StatusBadGateway)
	}
	if upstream.StatusCode < 200 || upstream.StatusCode >= 300 {
		return web.Text(string(body)).WithStatus(upstream.StatusCode).WithHeader("Content-Type", "application/json; charset=utf-8")
	}

	var catalog catalogResponse
	if err := json.Unmarshal(body, &catalog); err != nil {
		return web.JSON(map[string]string{"error": "The game catalog returned invalid JSON"}).WithStatus(http.StatusBadGateway)
	}
	for _, game := range catalog.Games {
		if launch, ok := game["launch_url"].(string); ok && launch != "" && launch[0] == '/' {
			game["launch_url"] = casinoOrigin + launch
		}
		if fallback, ok := game["default_thumbnail_url"].(string); !ok || fallback == "" || fallback[0] == '/' {
			game["default_thumbnail_url"] = "/royal-reels/thumbnails/default.svg"
		}
	}
	response, err := json.Marshal(catalog)
	if err != nil {
		return web.JSON(map[string]string{"error": "Unable to encode the game catalog"}).WithStatus(http.StatusBadGateway)
	}
	return web.Text(string(response)).
		WithHeader("Content-Type", "application/json; charset=utf-8").
		WithHeader("Cache-Control", "no-store")
}
