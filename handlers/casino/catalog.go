package casino

import (
	"io"
	"net/http"
	"time"

	"go.laravel.com/web"
)

const catalogURL = "https://casino.dev.seqr.link/api/catalog"

var catalogClient = &http.Client{Timeout: 10 * time.Second}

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

	response := web.Text(string(body)).
		WithStatus(upstream.StatusCode).
		WithHeader("Content-Type", "application/json; charset=utf-8").
		WithHeader("Cache-Control", "no-store")
	return response
}
