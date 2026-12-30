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

// Settings is the admin resource for application name/value settings.
type Settings struct{ admin.Base[models.Setting] }

func (Settings) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "settings",
		Label:       "Settings",
		Singular:    "setting",
		Icon:        "settings",
		Group:       "Configuration",
		DefaultSort: "name",
		Search:      []string{"name"},
	}
}

func (Settings) Table() []column.Column {
	return []column.Column{
		column.Text("name").Sortable().Searchable(),
		column.Text("value").Component("setting-value"),
		column.Boolean("secret"),
	}
}

func (Settings) Form() []field.Field {
	return []field.Field{
		field.Text("name").Required().Max(255).Unique("settings", "name"),
		field.Toggle("secret").Label("Secret").Help("Treat this value as a credential and use a concealed input."),
		field.Text("value").Component("setting-secret").VisibleWhen("secret", true),
		field.Textarea("value").VisibleWhen("secret", false),
	}
}

func (Settings) Detail() []column.Column {
	return []column.Column{
		column.Text("name"),
		column.Text("value").Component("setting-value"),
		column.Boolean("secret"),
	}
}

// Can allows role-granted users to view, create, and update settings.
func (Settings) Can(r *web.Request, op admin.Op, _ *models.Setting) error {
	if op != admin.OpView && op != admin.OpCreate && op != admin.OpUpdate {
		return auth.Allow(false)
	}
	u := models.CurrentUser(r)
	if u == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "settings."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
