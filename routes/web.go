package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/liveupdates"
	"app/handlers/casino"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/casino-api/catalog", casino.Catalog)
	route.Get("/admin-live/events", liveupdates.Events)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
