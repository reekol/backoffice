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

// Currencies is the admin resource for the SIX ISO 4217 currency list.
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
		column.Text("conversion_ratio"),
		column.Text("conversion_base"),
		column.Text("conversion_time"),
	}
}

func (Currencies) Form() []field.Field {
	return []field.Field{
		field.Text("entity").Required().Max(255),
		field.Text("name").Required().Max(255),
		field.Text("alphabetic_code").Max(3),
		field.Text("numeric_code").Max(3),
		field.Text("minor_unit").Max(3),
		field.Number("conversion_ratio"),
		field.Text("conversion_base").Max(3),
		field.DateTime("conversion_time"),
	}
}

func (Currencies) Detail() []column.Column {
	return []column.Column{
		column.Text("entity"),
		column.Text("name"),
		column.Text("alphabetic_code"),
		column.Text("numeric_code"),
		column.Text("minor_unit"),
		column.Text("conversion_ratio"),
		column.Text("conversion_base"),
		column.Text("conversion_time"),
	}
}

// Can allows authorized administrators to view and edit currencies.
func (Currencies) Can(r *web.Request, op admin.Op, _ *models.Currency) error {
	if op != admin.OpView && op != admin.OpCreate && op != admin.OpUpdate {
		return auth.Allow(false)
	}
	u := models.CurrentUser(r)
	if u == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "currencies."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
