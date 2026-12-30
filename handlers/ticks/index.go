package ticks

import (
	"log/slog"
	"net/http"

	"app/access"
	"app/models"
	"app/services"

	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusForbidden)
	}

	allowed, err := access.HasPermission(r, user.ID, "admin.access")
	if err != nil {
		slog.ErrorContext(r, "check admin access for tick status", "error", err)
		return web.Abort(http.StatusInternalServerError)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	ticks, now := services.RunningTicks(r)
	return web.JSON(map[string]any{
		"data": map[string]any{
			"ticks":       ticks,
			"server_time": now,
		},
	})
}
