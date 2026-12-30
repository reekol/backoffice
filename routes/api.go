package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/currencies"
	"app/handlers/gamecatalog"
	"app/handlers/invoices"
	"app/handlers/requests"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/currencies/v3/latest", currencies.Latest)
	route.Get("/game-catalog", gamecatalog.Index)
	route.Get("/integrations/{id}/invoices", invoices.ForIntegration)
	route.Post("/requests", requests.Store)
	route.Get("/requests", requests.Index)
	route.Get("/requests/{ulid}", requests.Show)
	route.Delete("/requests/{ulid}", requests.Destroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
