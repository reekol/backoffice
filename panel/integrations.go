package panel

import (
	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

// Integrations is the admin resource for external integrations.
type Integrations struct{ admin.Base[models.Integration] }

func (Integrations) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "integrations",
		Label:       "Integrations",
		Singular:    "integration",
		Icon:        "plugin",
		Group:       "Configuration",
		DefaultSort: "name",
		Search:      []string{"name"},
	}
}

func (Integrations) Table() []column.Column {
	return []column.Column{
		column.Text("name").Sortable().Searchable(),
		column.Date("date_from").Sortable(),
		column.Date("date_to").Sortable(),
		column.Boolean("active"),
		column.Text("hold"),
	}
}

func (Integrations) Form() []field.Field {
	return []field.Field{
		field.Text("name").Required().Max(255),
		field.Password("secret").Required(),
		field.DateTime("date_from").Required(),
		field.DateTime("date_to").Required(),
		field.Toggle("active"),
		field.Number("hold"),
	}
}

func (Integrations) Detail() []column.Column {
	return []column.Column{
		column.Text("name"),
		column.Date("date_from"),
		column.Date("date_to"),
		column.Boolean("active"),
		column.Text("hold"),
	}
}

// Relations lists the endpoints owned by this integration.
func (Integrations) Relations() []admin.Relation {
	return []admin.Relation{
		admin.HasMany("endpoints", "integration_id"),
		admin.HasMany("stats", "integration_id"),
		admin.HasMany("invoices", "integration_id"),
	}
}

func (Integrations) Can(r *web.Request, op admin.Op, integration *models.Integration) error {
	u := models.CurrentUser(r)
	if u == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "integrations."+string(op))
	if err != nil {
		return err
	}
	if !allowed {
		return auth.Allow(false)
	}
	if integration != nil && op == admin.OpView {
		if err := syncIntegrationInvoices(r, integration.ID); err != nil {
			return err
		}
	}
	return auth.Allow(true)
}
