package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRequestEndpointAccessible(ctx context.Context) error {
	return schema.Alter(ctx, "requests", func(table *schema.Blueprint) {
		table.Boolean("endpoint_accessible").Default(false)
	})
}
