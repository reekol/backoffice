package panel

import (
	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"

	"app/models"
)

// Requests is a read-only admin resource for captured API requests.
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

func (Requests) Detail() []column.Column {
	return []column.Column{
		column.Text("ulid"),
		column.Date("timestamp"),
		column.Text("json"),
		column.Text("headers"),
	}
}
