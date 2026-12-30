package panel

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/filter"

	"app/access"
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
		Search:      []string{"ulid", "session_ulid", "engine_ulid", "type", "status", "engine_id", "endpoint_crc32"},
	}
}

func (Requests) Tabs() []admin.Tab {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	yesterday := today.AddDate(0, 0, -1)

	return []admin.Tab{
		admin.NewTab("today", "Today").
			WhereGe("timestamp", today).
			WhereLt("timestamp", today.AddDate(0, 0, 1)),
		admin.NewTab("yesterday", "Yesterday").
			WhereGe("timestamp", yesterday).
			WhereLt("timestamp", today),
	}
}

func (Requests) Table() []column.Column {
	return []column.Column{
		column.Text("ulid").Sortable().Searchable(),
		column.Text("session_ulid").Sortable().Searchable(),
		column.Text("engine_ulid").Sortable().Searchable(),
		column.Text("type").Sortable().Searchable(),
		column.Text("status").Sortable().Searchable(),
		column.Text("engine_id").Sortable().Searchable(),
		column.BelongsTo("integration_id", "integrations").Label("Integration"),
		column.BelongsTo("endpoint_id", "endpoints").Display("name").Label("Endpoint"),
		column.Text("endpoint_crc32").Sortable().Searchable(),
		column.Boolean("endpoint_accessible").Label("Endpoint accessible"),
		column.Text("timestamp").Sortable(),
	}
}

func (Requests) Filters() []filter.Filter {
	return []filter.Filter{
		filter.Text("ulid"),
		filter.Text("session_ulid"),
		filter.Text("engine_ulid"),
		filter.Text("type"),
		filter.Text("status"),
		filter.Text("engine_id"),
		filter.BelongsTo("integration_id", "integrations"),
		filter.BelongsTo("endpoint_id", "endpoints"),
		filter.Text("endpoint_crc32"),
		filter.DateRange("timestamp"),
	}
}

func (Requests) Form() []field.Field {
	return []field.Field{
		field.Text("ulid").ReadOnly(),
		field.Text("session_ulid").ReadOnly(),
		field.Text("engine_ulid").ReadOnly(),
		field.Text("type").ReadOnly(),
		field.Text("status").ReadOnly(),
		field.Text("engine_id").ReadOnly(),
		field.Text("endpoint_crc32").ReadOnly(),
		field.Textarea("json").Required().Component("json-editor"),
		field.Textarea("headers").Component("json-editor"),
		field.DateTime("timestamp").Required(),
	}
}

func (Requests) Detail() []column.Column {
	return []column.Column{
		column.Text("ulid"),
		column.Text("session_ulid"),
		column.Text("engine_ulid"),
		column.Text("type"),
		column.Text("status"),
		column.Text("engine_id"),
		column.BelongsTo("integration_id", "integrations").Label("Integration"),
		column.BelongsTo("endpoint_id", "endpoints").Display("name").Label("Endpoint"),
		column.Text("endpoint_crc32"),
		column.Boolean("endpoint_accessible").Label("Endpoint accessible"),
		column.Text("timestamp"),
		column.Text("json"),
		column.Text("headers"),
	}
}

// Can keeps request creation in the API while allowing admin edits and deletes.
func (Requests) Can(r *web.Request, op admin.Op, _ *models.Request) error {
	if op == admin.OpCreate {
		return auth.Allow(false)
	}
	u := models.CurrentUser(r)
	if u == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "requests."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
