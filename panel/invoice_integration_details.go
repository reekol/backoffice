package panel

import (
	"strconv"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// InvoiceIntegrationDetails loads the complete Integration model for the
// invoice's relation and presents its fields on the related record detail page.
type InvoiceIntegrationDetails struct{ admin.Base[models.Integration] }

func (InvoiceIntegrationDetails) Meta() admin.Meta {
	return admin.Meta{
		Slug:     "invoice-integration-details",
		Label:    "Integration details",
		Singular: "integration",
	}
}

func (InvoiceIntegrationDetails) InMenu(*web.Request) bool { return false }

// Table keeps the relation compact: opening the linked Integration shows its
// dedicated detail panel below.
func (InvoiceIntegrationDetails) Table() []column.Column {
	return []column.Column{
		column.Text("name").Label("Integration"),
	}
}

// Detail renders the complete linked Integration as a two-column panel.
func (InvoiceIntegrationDetails) Detail() []column.Column {
	return []column.Column{
		column.Section("Integration").Columns(2),
		column.Date("date_from").Label("Date from"),
		column.Date("date_to").Label("Date to"),
		column.Boolean("active").Label("Active"),
		column.Number("hold").Label("Hold"),
	}
}

// Query resolves the parent Invoice and then loads its complete Integration
// through the model interface, rather than querying Integration columns.
func (InvoiceIntegrationDetails) Query(r *web.Request, q *model.Builder[models.Integration]) *model.Builder[models.Integration] {
	values := r.URL.Query()
	if values.Get("parent") != "invoices" {
		return q.WhereEq("id", int64(-1))
	}

	invoiceID, err := strconv.ParseInt(values.Get("parent_id"), 10, 64)
	if err != nil || invoiceID <= 0 {
		return q.WhereEq("id", int64(-1))
	}

	invoice, err := model.Find[models.Invoice](r, invoiceID)
	if err != nil {
		return q.WhereEq("id", int64(-1))
	}

	integration, err := model.Find[models.Integration](r, invoice.IntegrationID)
	if err != nil {
		return q.WhereEq("id", int64(-1))
	}

	return q.WhereEq("id", integration.ID)
}

// Can reuses invoice view permission: integration details are part of the invoice.
func (InvoiceIntegrationDetails) Can(r *web.Request, op admin.Op, _ *models.Integration) error {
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
