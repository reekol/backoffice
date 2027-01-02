package panel

import (
	"strconv"
	"time"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// InvoiceMonthlyStats exposes only the selected invoice's monthly metrics.
// It is mounted as a relation below the invoice detail card, not as a menu item.
type InvoiceMonthlyStats struct{ admin.Base[models.Stats] }

func (InvoiceMonthlyStats) Meta() admin.Meta {
	return admin.Meta{
		Slug:     "invoice-monthly-stats",
		Label:    "Monthly stats",
		Singular: "metric",
	}
}

func (InvoiceMonthlyStats) InMenu(*web.Request) bool { return false }

func (InvoiceMonthlyStats) Table() []column.Column {
	return []column.Column{
		column.Text("name").Label("Metric").Component("invoice-stat-label"),
		column.Number("value").Label("EUR").Component("invoice-stat-eur"),
	}
}

// Query scopes the relation to the billing month of its parent invoice.
func (InvoiceMonthlyStats) Query(r *web.Request, q *model.Builder[models.Stats]) *model.Builder[models.Stats] {
	values := r.URL.Query()
	if values.Get("parent") != "invoices" {
		return q.WhereEq("id", int64(-1))
	}

	invoiceID, err := strconv.ParseInt(values.Get("parent_id"), 10, 64)
	if err != nil || invoiceID <= 0 {
		return q.WhereEq("id", int64(-1))
	}

	invoices, err := model.Query[models.Invoice]().WhereEq("id", invoiceID).Limit(1).Get(r)
	if err != nil || len(invoices) != 1 {
		return q.WhereEq("id", int64(-1))
	}

	start, err := time.ParseInLocation("2006-01", invoices[0].Month, time.UTC)
	if err != nil {
		return q.WhereEq("id", int64(-1))
	}
	end := start.AddDate(0, 1, 0)

	return model.Query[models.Stats]().WhereEq("integration_id", invoices[0].IntegrationID).
		WhereGe("time", start).
		WhereLt("time", end)
}

// Can reuses invoice view permission: monthly metrics are part of the invoice detail.
func (InvoiceMonthlyStats) Can(r *web.Request, op admin.Op, _ *models.Stats) error {
	user := models.CurrentUser(r)
	if user == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, user.ID, "invoices.view")
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
