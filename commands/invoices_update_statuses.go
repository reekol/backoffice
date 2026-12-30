package commands

import (
	"context"

	"go.laravel.com/console"

	"app/services"
)

type UpdateInvoiceStatuses struct{}

func (*UpdateInvoiceStatuses) Name() string {
	return "invoices:update-statuses"
}

func (*UpdateInvoiceStatuses) Description() string {
	return "Refresh invoice statuses based on billing month and payment state"
}

func (*UpdateInvoiceStatuses) Run(ctx context.Context, c *console.Console) error {
	updated, err := services.UpdateInvoiceStatuses(ctx)
	if err != nil {
		return err
	}

	c.Successf("Updated %d invoice statuses.", updated)
	return nil
}
