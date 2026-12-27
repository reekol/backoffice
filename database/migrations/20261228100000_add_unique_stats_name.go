package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUniqueStatsName(ctx context.Context) error {
	return schema.Alter(ctx, "stats", func(table *schema.Blueprint) {
		table.Unique("name")
	})
}
