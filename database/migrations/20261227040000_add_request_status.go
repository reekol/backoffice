package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRequestStatus(ctx context.Context) error {
	return schema.Alter(ctx, "requests", func(table *schema.Blueprint) {
		table.String("status").Default("")
	})
}
