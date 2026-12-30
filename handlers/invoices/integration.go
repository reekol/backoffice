package invoices

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

type payment struct {
	IntegrationID int64      `db:"integration_id"`
	Month         string     `db:"month"`
	PaidAt        *time.Time `db:"paid_at"`
}

// ForIntegration returns invoice summaries calculated from the integration's related Stats.
func ForIntegration(r *web.Request) *web.Response {
	u := models.CurrentUser(r)
	if u == nil {
		return web.Fail(&web.Error{Status: http.StatusUnauthorized, Message: "unauthorized"})
	}
	allowed, err := access.HasPermission(r, u.ID, "integrations.view")
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: "forbidden"})
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Message: "integration not found"})
	}
	integrations, err := model.Query[models.Integration]().With("stats").WhereEq("id", id).Limit(1).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(integrations) == 0 {
		return web.Fail(&web.Error{Status: http.StatusNotFound, Message: "integration not found"})
	}
	integration := integrations[0]

	payments, err := db.Table("invoice_payments").WhereEq("integration_id", id).Get[payment](r)
	if err != nil {
		return web.Fail(err)
	}
	paid := make(map[string]bool, len(payments))
	for _, p := range payments {
		if p.PaidAt != nil {
			paid[p.Month] = true
		}
	}

	monthly := make(map[string]map[string]float64)
	prefix := "stats." + integration.Name + "."
	for _, stat := range integration.Stats {
		if !strings.HasPrefix(stat.Name, prefix) {
			continue
		}
		parts := strings.Split(strings.TrimPrefix(stat.Name, prefix), ".")
		if len(parts) != 3 || parts[1] != "eur" {
			continue
		}
		if _, err := time.Parse("2006-01", parts[0]); err != nil {
			continue
		}
		if monthly[parts[0]] == nil {
			monthly[parts[0]] = map[string]float64{}
		}
		switch parts[2] {
		case "deposits", "withdrawals", "ggr", "hold":
			monthly[parts[0]][parts[2]] = stat.Value
		}
	}

	currentMonth := time.Now().UTC().Format("2006-01")
	rows := make([]map[string]any, 0, len(monthly))
	for month, values := range monthly {
		status := "Proforma"
		if month < currentMonth {
			status = "Unpaid"
		}
		if paid[month] {
			status = "Paid"
		}
		rows = append(rows, map[string]any{
			"month": month,
			"deposits": values["deposits"],
			"withdrawals": values["withdrawals"],
			"ggr": values["ggr"],
			"hold": values["hold"],
			"status": status,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return fmt.Sprint(rows[i]["month"]) > fmt.Sprint(rows[j]["month"]) })
	return web.JSON(map[string]any{"data": rows})
}
