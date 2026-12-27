package panel

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"

	"app/models"
)

// Requests is an admin resource for captured API requests.
type Requests struct{ admin.Base[models.Request] }

func (Requests) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "requests",
		Label:       "Requests",
		Singular:    "request",
		Icon:        "activity",
		Group:       "Monitoring",
		DefaultSort: "-timestamp",
		Search:      []string{"ulid"},
	}
}

func (Requests) Table() []column.Column {
	return []column.Column{
		column.Text("ulid").Sortable().Searchable(),
		column.Date("timestamp").Sortable(),
	}
}

func (Requests) Form() []field.Field {
	return []field.Field{
		field.Text("ulid").ReadOnly(),
		field.Textarea("json").Required().Component("json-editor"),
		field.Textarea("headers").Component("json-editor"),
		field.DateTime("timestamp").Required(),
	}
}

func (Requests) Detail() []column.Column {
	return []column.Column{
		column.Text("ulid"),
		column.Date("timestamp"),
		column.Text("json"),
		column.Text("headers"),
	}
}

// Can keeps request creation in the API while allowing admin edits and deletes.
func (Requests) Can(_ *web.Request, op admin.Op, _ *models.Request) error {
	if op == admin.OpCreate {
		return auth.Allow(false)
	}
	return nil
}
