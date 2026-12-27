package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRequestEngineID(ctx context.Context) error {
	return schema.Alter(ctx, "requests", func(table *schema.Blueprint) {
		table.String("engine_id").Default("")
	})
}
