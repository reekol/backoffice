package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Unique("name")
		table.Text("value")
		table.Timestamps()
	})
}
