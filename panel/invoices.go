package panel

import (
	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/filter"
	"go.laravel.com/auth"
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
		column.Badge("status").Sortable().Tones(map[any]string{
			models.InvoiceStatusProForma: "neutral",
			models.InvoiceStatusFinal:    "accent",
			models.InvoiceStatusPaid:     "positive",
			models.InvoiceStatusPastDue:  "danger",
		}),
		column.Date("paid_at").Sortable().Label("Paid at"),
		column.Text("created_at").Sortable().Component("full-datetime"),
	}
}

func (Invoices) Form() []field.Field {
	return []field.Field{
		field.Text("ulid").Label("ULID").Required(),
		field.BelongsTo("integration_id", "integrations").Display("name").Label("Integration").Required(),
		field.Text("month").Required().Regex("^[0-9]{4}-(0[1-9]|1[0-2])$").Help("Billing month in YYYY-MM format."),
		field.Select("status").Options([]field.Option{
			{Value: models.InvoiceStatusProForma, Label: models.InvoiceStatusProForma},
			{Value: models.InvoiceStatusFinal, Label: models.InvoiceStatusFinal},
			{Value: models.InvoiceStatusPaid, Label: models.InvoiceStatusPaid},
			{Value: models.InvoiceStatusPastDue, Label: models.InvoiceStatusPastDue},
		}).Required(),
		field.DateTime("paid_at").Label("Paid at"),
		field.Section("Integration snapshot"),
		field.Text("integration_name").Label("Integration name"),
		field.DateTime("integration_date_from").Label("Date from"),
		field.DateTime("integration_date_to").Label("Date to"),
		field.Toggle("integration_active").Label("Active"),
		field.Number("integration_hold_value").Label("Hold (%)"),
		field.Section("Monthly Stats snapshot"),
		field.Textarea("stats_snapshot").Label("Monthly Stats (JSON)").Help("Edit the stored monthly statistics snapshot as JSON."),
	}
}

func (Invoices) Detail() []column.Column {
	return []column.Column{
		column.Text("ulid").Label("ULID"),
		column.BelongsTo("integration_id", "integrations").Display("name").Label("Integration"),
		column.Text("month"),
		column.Badge("status").Tones(map[any]string{
			models.InvoiceStatusProForma: "neutral",
			models.InvoiceStatusFinal:    "accent",
			models.InvoiceStatusPaid:     "positive",
			models.InvoiceStatusPastDue:  "danger",
		}),
		column.Date("paid_at").Label("Paid at"),
		column.Text("created_at").Component("full-datetime"),
		column.Text("updated_at").Component("full-datetime"),
		column.Section("Integration snapshot").Columns(2),
		column.Text("integration_name").Label("Name"),
		column.Date("integration_date_from").Label("Date from"),
		column.Date("integration_date_to").Label("Date to"),
		column.Boolean("integration_active").Label("Active"),
		column.Number("integration_hold_value").Label("Hold (%)"),
		column.Section("Monthly Stats snapshot").Columns(1),
		column.Text("stats_snapshot").Label("Monthly Stats").Component("invoice-stats-table"),
	}
}

func (Invoices) Filters() []filter.Filter {
	return []filter.Filter{
		filter.BelongsTo("integration_id", "integrations").Display("name"),
		filter.Text("month"),
		filter.Select("status").Options([]field.Option{
			{Value: models.InvoiceStatusProForma, Label: models.InvoiceStatusProForma},
			{Value: models.InvoiceStatusFinal, Label: models.InvoiceStatusFinal},
			{Value: models.InvoiceStatusPaid, Label: models.InvoiceStatusPaid},
			{Value: models.InvoiceStatusPastDue, Label: models.InvoiceStatusPastDue},
		}),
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

// Relations lists the monthly statistics for the invoice's single integration.
func (Invoices) Relations() []admin.Relation {
	return []admin.Relation{
		admin.HasMany("invoice-monthly-stats", "integration_id").Label("Monthly stats"),
	}
}
