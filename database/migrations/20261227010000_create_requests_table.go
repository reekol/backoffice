package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRequestsTable(ctx context.Context) error {
	return schema.Create(ctx, "requests", func(table *schema.Blueprint) {
		table.ID()
		table.String("ulid").Unique()
		table.Text("json")
		table.Text("headers")
		table.Timestamp("timestamp").Index()
	})
}
