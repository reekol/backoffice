package panel

import (
	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/filter"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"strings"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// Invoices is the admin resource for integration invoices.
type Invoices struct{ admin.Base[models.Invoice] }

func (Invoices) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "invoices",
		Label:       "Invoices",
		Singular:    "invoice",
		Icon:        "receipt",
		Group:       "Billing",
		DefaultSort: "-month",
		Search:      []string{"ulid", "month"},
	}
}

func (Invoices) Table() []column.Column {
	return []column.Column{
		column.Text("ulid").Label("ULID").Searchable(),
		column.BelongsTo("integration_id", "integrations").Display("name").Label("Integration"),
		column.Text("month").Sortable().Searchable(),
		column.Date("paid_at").Sortable().Label("Paid at"),
		column.Date("created_at").Sortable(),
	}
}

func (Invoices) Form() []field.Field {
	return []field.Field{
		field.BelongsTo("integration_id", "integrations").Display("name").Required(),
		field.Text("month").Required().Regex("^[0-9]{4}-(0[1-9]|1[0-2])$").Help("Billing month in YYYY-MM format."),
		field.DateTime("paid_at"),
	}
}

func (Invoices) Detail() []column.Column {
	return []column.Column{
		column.Text("ulid").Label("ULID"),
		column.BelongsTo("integration_id", "integrations").Display("name").Label("Integration"),
		column.Text("month"),
		column.Date("paid_at").Label("Paid at"),
		column.Date("created_at"),
		column.Date("updated_at"),
		column.Section("Monthly stats").Columns(1),
		column.Text("id").Label("Integration statistics").Component("invoice-monthly-stats").Span(2),
	}
}

// Query eager-loads the invoice's integration and its Stats on the detail
// endpoint. Avoid loading every integration's full Stats history on invoice lists.
func (Invoices) Query(r *web.Request, q *model.Builder[models.Invoice]) *model.Builder[models.Invoice] {
	if r != nil && strings.Contains(r.URL.Path, "/api/view/invoices/") {
		return q.With("integration", "integration.stats")
	}
	return q
}

func (Invoices) Filters() []filter.Filter {
	return []filter.Filter{
		filter.BelongsTo("integration_id", "integrations").Display("name"),
		filter.Text("month"),
		filter.DateRange("paid_at"),
	}
}

// Can applies the invoice resource permissions for every admin operation.
func (Invoices) Can(r *web.Request, op admin.Op, _ *models.Invoice) error {
	user := models.CurrentUser(r)
	if user == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, user.ID, "invoices."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
