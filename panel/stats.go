package panel

import (
	"go.laravel.com/auth"

	"app/access"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/field"
	"github.com/tungstengo/tungsten/admin/filter"

	"app/models"
)

// Stats is the admin resource for named numeric metrics.
type Stats struct{ admin.Base[models.Stats] }

func (Stats) Meta() admin.Meta {
	return admin.Meta{
		Slug:        "stats",
		Label:       "Stats",
		Singular:    "stat",
		Icon:        "chart-column",
		Group:       "Monitoring",
		DefaultSort: "-time",
		Search:      []string{"name"},
	}
}

func (Stats) Table() []column.Column {
	return []column.Column{
		column.Text("name").Sortable().Searchable(),
		column.BelongsTo("integration_id", "integrations"),
		column.Money("value").Currency("EUR").Sortable(),
		column.Date("time").Sortable(),
	}
}

func (Stats) Form() []field.Field {
	return []field.Field{
		field.Text("name").Required(),
		field.BelongsTo("integration_id", "integrations"),
		field.Number("value").Required(),
		field.DateTime("time").Required(),
	}
}

func (Stats) Detail() []column.Column {
	return []column.Column{
		column.Text("name"),
		column.BelongsTo("integration_id", "integrations"),
		column.Money("value").Currency("EUR"),
		column.Date("time"),
	}
}

func (Stats) Filters() []filter.Filter {
	return []filter.Filter{
		filter.BelongsTo("integration_id", "integrations").Display("name"),
	}
}

// Can applies the dynamic stats resource permissions.
func (Stats) Can(r *web.Request, op admin.Op, _ *models.Stats) error {
	u := models.CurrentUser(r)
	if u == nil {
		return auth.Allow(false)
	}
	allowed, err := access.HasPermission(r, u.ID, "stats."+string(op))
	if err != nil {
		return err
	}
	return auth.Allow(allowed)
}
