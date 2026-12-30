package panel

import (
	"fmt"
	"net/url"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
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

// Relations lists the records owned by this integration.
func (Integrations) Actions() []action.Action {
	return []action.Action{
		action.Row("view_invoices", "View monthly invoices").Icon("file-text").Handle(func(_ *web.Request, in action.Input) (action.Result, error) {
			if len(in.IDs) != 1 {
				return action.Result{}, fmt.Errorf("select one integration")
			}
			id := fmt.Sprint(in.IDs[0])
			return action.Redirect("/admin/p/invoices?integration_id=" + url.QueryEscape(id)), nil
		}),
	}
}

func (Integrations) Relations() []admin.Relation {
	return []admin.Relation{
		admin.HasMany("endpoints", "integration_id"),
		admin.HasMany("stats", "integration_id"),
	}
}

func (Integrations) Can(r *web.Request, op admin.Op, _ *models.Integration) error {
	u := models.CurrentUser(r)
	if u == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "integrations."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
