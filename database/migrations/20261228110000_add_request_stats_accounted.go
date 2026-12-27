package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRequestStatsAccounted(ctx context.Context) error {
	return schema.Alter(ctx, "requests", func(table *schema.Blueprint) {
		table.Boolean("stats_accounted").Default(false)
	})
}
