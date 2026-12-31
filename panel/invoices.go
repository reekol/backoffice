package panel

import (
	"strings"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/filter"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// BelongsToText returns the dotted field path for a text column backed by a
// belongs-to relation. The resource slug is converted to the model relation
// name (for example, "integrations" becomes "integration").
func BelongsToText(_ string, resource, display, _ string) string {
	relation := strings.TrimSuffix(resource, "s")
	return relation + "." + display
}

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
		column.Text(BelongsToText("integration_id", "integrations", "name", "Integration")).Label("Integration"),
		column.Text(BelongsToText("integration_id", "integrations", "date_from", "Date from")).Label("Date from"),
		column.Text(BelongsToText("integration_id", "integrations", "date_to", "Date to")).Label("Date to"),
		column.Text(BelongsToText("integration_id", "integrations", "active", "Active")).Label("Active"),
		column.Text(BelongsToText("integration_id", "integrations", "hold", "Hold")).Label("Hold"),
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
		field.BelongsTo("integration_id", "integrations").Display("name").Required(),
		field.Text("month").Required().Regex("^[0-9]{4}-(0[1-9]|1[0-2])$").Help("Billing month in YYYY-MM format."),
		field.Select("status").Options([]field.Option{
			{Value: models.InvoiceStatusProForma, Label: models.InvoiceStatusProForma},
			{Value: models.InvoiceStatusFinal, Label: models.InvoiceStatusFinal},
			{Value: models.InvoiceStatusPaid, Label: models.InvoiceStatusPaid},
			{Value: models.InvoiceStatusPastDue, Label: models.InvoiceStatusPastDue},
		}).Required(),
		field.DateTime("paid_at"),
	}
}

func (Invoices) Detail() []column.Column {
	return []column.Column{
		column.Text("ulid").Label("ULID"),
		column.Text(BelongsToText("integration_id", "integrations", "name", "Integration")).Label("Integration"),
		column.Text(BelongsToText("integration_id", "integrations", "date_from", "Date from")).Label("Date from"),
		column.Text(BelongsToText("integration_id", "integrations", "date_to", "Date to")).Label("Date to"),
		column.Text(BelongsToText("integration_id", "integrations", "active", "Active")).Label("Active"),
		column.Text(BelongsToText("integration_id", "integrations", "hold", "Hold")).Label("Hold"),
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
