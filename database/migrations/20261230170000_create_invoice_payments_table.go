package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// invoice_payments stores only the payment marker for a month.
// Invoice periods and financial values are derived from monthly Stats.
func createInvoicePaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "invoice_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("integration_id").Constrained().CascadeOnDelete()
		table.String("month")
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
		table.Unique("integration_id", "month")
	})
}
