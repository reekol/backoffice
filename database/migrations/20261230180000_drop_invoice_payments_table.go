package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// dropInvoicePaymentsTable removes the invoice payment markers now that
// the invoices feature has been retired.
func dropInvoicePaymentsTable(ctx context.Context) error {
	return schema.DropIfExists(ctx, "invoice_payments")
}
