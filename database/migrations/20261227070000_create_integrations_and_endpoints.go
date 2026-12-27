package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIntegrationsAndEndpoints(ctx context.Context) error {
	if err := createIntegrationsTable(ctx); err != nil {
		return err
	}
	return createEndpointsTable(ctx)
}

func createIntegrationsTable(ctx context.Context) error {
	return schema.Create(ctx, "integrations", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("secret")
		table.Timestamp("date_from")
		table.Timestamp("date_to")
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
}

func createEndpointsTable(ctx context.Context) error {
	return schema.Create(ctx, "endpoints", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("integration_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("url")
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
}
