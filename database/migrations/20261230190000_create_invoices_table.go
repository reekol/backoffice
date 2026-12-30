package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createInvoicesTable stores one invoice payment state per integration and month.
// Invoice financial values remain derived from the integration's monthly Stats.
func createInvoicesTable(ctx context.Context) error {
	return schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("integration_id").Constrained().CascadeOnDelete()
		table.String("month")
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
		table.Unique("integration_id", "month")
	})
}
