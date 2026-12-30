package panel

import (
	"time"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// Invoices is a read-only resource. Invoice financial values are sourced live
// from Stats; this resource exposes invoice identity and payment state.
type Invoices struct{ admin.Base[models.Invoice] }

func (Invoices) Meta() admin.Meta {
	return admin.Meta{Slug:"invoices", Label:"Invoices", Singular:"invoice", Icon:"file-text", Group:"Finance", DefaultSort:"month", Search:[]string{"month"}}
}

func (Invoices) Table() []column.Column {
	return []column.Column{
		column.BelongsTo("integration_id", "integrations").Label("Integration"),
		column.Text("month").Sortable(),
		column.Badge("status"),
		column.DateTime("paid_at").Label("Paid at"),
	}
}

func (Invoices) Detail() []column.Column {
	return []column.Column{
		column.BelongsTo("integration_id", "integrations").Label("Integration"),
		column.Text("month"),
		column.Badge("status"),
		column.DateTime("paid_at").Label("Paid at"),
	}
}

func (Invoices) Relations() []admin.Relation {
	return []admin.Relation{admin.BelongsTo("integration_id", "integrations")}
}

func (Invoices) Can(r *web.Request, op admin.Op, _ *models.Invoice) error {
	u:=models.CurrentUser(r)
	if u==nil { return auth.Allow(false) }
	allowed,err:=access.HasPermission(r,u.ID,"invoices.view")
	if err!=nil { return err }
	return auth.Allow(allowed && op=="view")
}

func invoiceStatus(month string, paidAt *time.Time) string {
	if paidAt!=nil { return "Paid" }
	if month < time.Now().UTC().Format("2006-01") { return "Unpaid" }
	return "Proforma"
}
