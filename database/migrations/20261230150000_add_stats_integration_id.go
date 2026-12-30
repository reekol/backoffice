package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStatsIntegrationID(ctx context.Context) error {
	return schema.Alter(ctx, "stats", func(table *schema.Blueprint) {
		table.ForeignID("integration_id").Nullable().References("integrations").NullOnDelete()
	})
}
