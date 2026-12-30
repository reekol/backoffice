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

// Endpoints is the admin resource for integration endpoints.
type Endpoints struct{ admin.Base[models.Endpoint] }

func (Endpoints) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "endpoints",
		Label:       "Endpoints",
		Singular:    "endpoint",
		Icon:        "webhook",
		Group:       "Configuration",
		DefaultSort: "name",
		Search:      []string{"name", "url", "crc32"},
	}
}

func (Endpoints) Table() []column.Column {
	return []column.Column{
		column.Text("name").Sortable().Searchable(),
		column.BelongsTo("integration_id", "integrations"),
		column.Text("url").Searchable(),
		column.Text("crc32").Searchable(),
		column.Boolean("active"),
	}
}

func (Endpoints) Form() []field.Field {
	return []field.Field{
		field.BelongsTo("integration_id", "integrations").Required(),
		field.Text("name").Required().Max(255),
		field.Text("url").Required().Max(2048),
		field.Toggle("active"),
	}
}

func (Endpoints) Detail() []column.Column {
	return []column.Column{
		column.Text("name"),
		column.BelongsTo("integration_id", "integrations"),
		column.Text("url"),
		column.Text("crc32"),
		column.Boolean("active"),
	}
}

func (Endpoints) Filters() []filter.Filter {
	return []filter.Filter{
		filter.BelongsTo("integration_id", "integrations"),
		filter.Boolean("active"),
	}
}

func (Endpoints) Can(r *web.Request, op admin.Op, _ *models.Endpoint) error {
	u := models.CurrentUser(r)
	if u == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "endpoints."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
