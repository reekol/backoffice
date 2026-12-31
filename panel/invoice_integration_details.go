package panel

import (
	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// InvoiceIntegrationDetails is a one-row relation that renders the linked
// integration's configuration as a standalone table below the invoice detail.
type InvoiceIntegrationDetails struct{ admin.Base[models.Invoice] }

func (InvoiceIntegrationDetails) Meta() admin.Meta {
	return admin.Meta{
		Slug:     "invoice-integration-details",
		Label:    "Integration details",
		Singular: "integration details",
	}
}

func (InvoiceIntegrationDetails) InMenu(*web.Request) bool { return false }

func (InvoiceIntegrationDetails) Table() []column.Column {
	return []column.Column{
		column.BelongsTo("integration_id", "integrations").Display("date_from").Label("Date from"),
		column.BelongsTo("integration_id", "integrations").Display("date_to").Label("Date to"),
		column.BelongsTo("integration_id", "integrations").Display("active").Label("Active"),
		column.BelongsTo("integration_id", "integrations").Display("hold").Label("Hold"),
	}
}

// Can reuses invoice view permission: integration details are part of the invoice.
func (InvoiceIntegrationDetails) Can(r *web.Request, op admin.Op, _ *models.Invoice) error {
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
