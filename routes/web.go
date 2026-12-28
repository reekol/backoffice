package routes

import (
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/gamecatalog"
	"app/handlers/liveupdates"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/admin-live/events", liveupdates.Events)
	route.Get("/frontend/game-catalog", gamecatalog.IndexFrontend)

	route.Fallback(func(r *web.Request) *web.Response {
		// The router only accepts parameters that occupy a complete path segment.
		// Keep the public /g:{id} URL format by dispatching it from the fallback.
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/frontend/game-palette/") {
			return gamecatalog.ThumbnailPalette(r)
		}
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/g:") {
			return gamecatalog.FrontendGame(r)
		}
		return web.Abort(http.StatusNotFound)
	})
}
