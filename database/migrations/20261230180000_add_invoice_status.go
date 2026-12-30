package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addInvoiceStatus(ctx context.Context) error {
	return schema.Table(ctx, "invoice_payments", func(table *schema.Blueprint) {
		table.String("status").Default("Proforma")
	})
}
