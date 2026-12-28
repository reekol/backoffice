package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameCatalogTable(ctx context.Context) error {
	return schema.Create(ctx, "game_catalog", func(table *schema.Blueprint) {
		table.ID()
		table.String("container_id").Unique()
		table.String("name").Unique()
		table.String("group")
		table.Text("description")
		table.Text("icon")
		table.Text("href")
		table.Text("integ_url_demo")
		table.Text("configuration")
		table.Text("configuration_ui")
		table.Text("broadcast_receiver")
		table.String("state")
		table.Boolean("running").Default(false)
		table.Text("labels")
		table.Timestamp("last_seen_at")
		table.Timestamps()
	})
}
