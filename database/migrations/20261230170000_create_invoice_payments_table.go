package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvoicePaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "invoice_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("integration_id").Constrained().CascadeOnDelete()
		table.String("month")
		table.String("status").Default("Proforma")
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
		table.Unique("integration_id", "month")
	})
}
