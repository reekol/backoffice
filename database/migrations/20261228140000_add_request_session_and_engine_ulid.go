package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRequestSessionAndEngineULID(ctx context.Context) error {
	return schema.Alter(ctx, "requests", func(table *schema.Blueprint) {
		table.String("session_ulid").Default("")
		table.String("engine_ulid").Default("")
	})
}
