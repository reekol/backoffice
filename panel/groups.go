package panel

import (
	"encoding/json"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"

	"app/access"
	"app/models"
)

// Groups manages dynamic roles. The Administrators role is immutable.
type Groups struct{ admin.Base[models.Group] }

func (Groups) Meta() admin.Meta {
	return admin.Meta{
		Slug: "groups", Label: "Roles", Singular: "role", Icon: "shield",
		Group: "Administration", DefaultSort: "name", Search: []string{"name", "slug"},
	}
}

func (Groups) Table() []column.Column {
	return []column.Column{
		column.Text("name").Sortable().Searchable(),
		column.Text("slug").Sortable(),
		column.Text("description"),
	}
}

func (Groups) Form() []field.Field {
	return []field.Field{
		field.Text("name").Required().Max(120),
		field.Text("slug").Required().Max(120).Regex("^[a-z0-9]+([_-][a-z0-9]+)*$").Unique("groups", "slug"),
		field.Textarea("description"),
		field.CheckboxList("permissions").Options(access.PermissionOptions()),
	}
}

func (Groups) Can(r *web.Request, op admin.Op, group *models.Group) error {
	if group != nil && group.Slug == access.AdministratorsSlug && op != admin.OpView {
		return auth.Allow(false)
	}
	u := models.CurrentUser(r)
	if u == nil { return auth.Allow(false) }
	ok, err := access.IsAdministrator(r, u.ID)
	if err != nil { return err }
	if !ok {
		return auth.Deny("Only administrators may manage roles.")
	}
	return nil
}

// Keep JSON grants valid even if a crafted request bypasses the checkbox UI.
func (Groups) ValidatePermissions(g *models.Group) error {
	var grants []string
	if err := json.Unmarshal([]byte(g.Permissions), &grants); err != nil {
		return auth.Deny("Role permissions must be a JSON array.")
	}
	return nil
}
