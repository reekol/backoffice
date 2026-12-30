package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUserActivationPeriod(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("active").Default(true)
		table.Timestamp("active_from").Nullable()
		table.Timestamp("active_to").Nullable()
	})
}
