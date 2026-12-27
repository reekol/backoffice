package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStatsTable(ctx context.Context) error {
	return schema.Create(ctx, "stats", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Float("value")
		table.Timestamp("time")
	})
}
