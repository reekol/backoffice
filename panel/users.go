package panel

import (
	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/filter"

	"app/models"
)

// Users is the admin panel resource for models.User. Written by the
// installer, which listed it in the panel's Resources: review the guesses.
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
		column.Date("email_verified_at").Sortable(),
		column.Date("created_at").Since().Sortable(),
	}
}

func (Users) Form() []field.Field {
	return []field.Field{
		field.Text("name").Max(255).Required(),
		field.Email("email").Required().Unique("users", "email"),
		field.DateTime("email_verified_at"),
		field.Password("password").Min(8).Required(),
	}
}

func (Users) Filters() []filter.Filter {
	return []filter.Filter{
		filter.DateRange("email_verified_at"),
		filter.DateRange("created_at"),
	}
}
