package routes

import (
	"net/http"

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
	route.Get("/g:{id}", gamecatalog.FrontendGame)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
