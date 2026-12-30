package panel

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"

	"app/access"
	"app/models"
)

// Currencies is a read-only admin resource for the SIX ISO 4217 list.
type Currencies struct{ admin.Base[models.Currency] }

func (Currencies) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "currencies",
		Label:       "Currencies",
		Singular:    "currency",
		Icon:        "coins",
		Group:       "Configuration",
		DefaultSort: "alphabetic_code",
		Search:      []string{"entity", "name", "alphabetic_code", "numeric_code"},
	}
}

func (Currencies) Table() []column.Column {
	return []column.Column{
		column.Text("entity").Sortable().Searchable(),
		column.Text("name").Sortable().Searchable(),
		column.Text("alphabetic_code").Sortable().Searchable(),
		column.Text("numeric_code").Sortable(),
		column.Text("minor_unit").Sortable(),
		column.Number("conversion_ratio"),
		column.Text("conversion_base"),
		column.DateTime("conversion_time"),
	}
}

func (Currencies) Form() []field.Field {
	return []field.Field{
		field.Text("entity").ReadOnly(),
		field.Text("name").ReadOnly(),
		field.Text("alphabetic_code").ReadOnly(),
		field.Text("numeric_code").ReadOnly(),
		field.Text("minor_unit").ReadOnly(),
		field.Number("conversion_ratio").ReadOnly(),
		field.Text("conversion_base").ReadOnly(),
		field.DateTime("conversion_time").ReadOnly(),
	}
}

func (Currencies) Detail() []column.Column {
	return []column.Column{
		column.Text("entity"),
		column.Text("name"),
		column.Text("alphabetic_code"),
		column.Text("numeric_code"),
		column.Text("minor_unit"),
		column.Number("conversion_ratio"),
		column.Text("conversion_base"),
		column.DateTime("conversion_time"),
	}
}

// Can keeps the SIX-maintained currency list read-only in the admin panel.
func (Currencies) Can(r *web.Request, op admin.Op, _ *models.Currency) error {
	if op != admin.OpView {
		return auth.Allow(false)
	}
	u := models.CurrentUser(r)
	if u == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "admin.access")
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
