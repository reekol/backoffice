package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addInvoiceStatus(ctx context.Context) error {
	return schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.String("status").Default("Pro forma")
	})
}
