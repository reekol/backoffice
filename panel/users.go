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

// Users is the admin panel resource for models.User.
type Users struct{ admin.Base[models.User] }

func (Users) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "users",
		Label:       "Users",
		Singular:    "user",
		Icon:        "users",
		DefaultSort: "-created_at",
	}
}

func (Users) Table() []column.Column {
	return []column.Column{
		column.Text("name").Sortable().Searchable(),
		column.Text("email"),
		column.Toggle("active"),
		column.Date("active_from").Sortable(),
		column.Date("active_to").Sortable(),
		column.BelongsToMany("groups", "groups").
			Through("group_user", "user_id", "group_id").
			VisibleTo(func(r *web.Request) bool {
				u := models.CurrentUser(r)
				if u == nil {
					return false
				}
				ok, _ := access.IsAdministrator(r, u.ID)
				return ok
			}),
		column.Date("email_verified_at").Sortable(),
		column.Date("created_at").Since().Sortable(),
	}
}

func (Users) Form() []field.Field {
	return []field.Field{
		field.Text("name").Max(255).Required(),
		field.Email("email").Required().Unique("users", "email"),
		field.Toggle("active").Default(true),
		field.DateTime("active_from").Help("The account cannot be used before this time."),
		field.DateTime("active_to").Help("The account cannot be used after this time."),
		field.DateTime("email_verified_at"),
		field.Password("password").Min(8).Required(),
		field.BelongsToMany("groups", "groups").
			Through("group_user", "user_id", "group_id").
			VisibleTo(func(r *web.Request) bool {
				u := models.CurrentUser(r)
				if u == nil {
					return false
				}
				ok, _ := access.IsAdministrator(r, u.ID)
				return ok
			}),
	}
}

func (Users) Filters() []filter.Filter {
	return []filter.Filter{
		filter.Boolean("active").Labels("Active", "Inactive"),
		filter.DateRange("active_from"),
		filter.DateRange("active_to"),
		filter.DateRange("email_verified_at"),
		filter.DateRange("created_at"),
	}
}

// Can enforces user permissions and protects the administrator account.
func (Users) Can(r *web.Request, op admin.Op, user *models.User) error {
	current := models.CurrentUser(r)
	if current == nil {
		return auth.Allow(false)
	}
	if user != nil {
		isAdmin, err := access.IsAdministrator(r, user.ID)
		if err != nil {
			return err
		}
		if isAdmin && op != admin.OpView {
			isSuperAdmin, err := access.IsSuperAdmin(r, current.ID)
			if err != nil {
				return err
			}
			if !isSuperAdmin {
				return auth.Allow(false)
			}
		}
	}
	allowed, err := access.HasPermission(r, current.ID, "users."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
