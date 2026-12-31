package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func addInvoiceIntegrationSnapshot(ctx context.Context) error {
	if err := schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.String("integration_name").Default("")
		table.Timestamp("integration_date_from").Nullable()
		table.Timestamp("integration_date_to").Nullable()
		table.Boolean("integration_active").Default(false)
		table.Float("integration_hold_value").Default(0)
	}); err != nil {
		return err
	}

	// Existing invoices cannot recover their original integration state. Seed
	// their snapshot from the integration values available at migration time.
	invoices, err := model.Query[models.Invoice]().With("integration").Get(ctx)
	if err != nil {
		return err
	}
	for _, invoice := range invoices {
		if invoice.Integration == nil {
			continue
		}
		integration := invoice.Integration
		if _, err := db.Table("invoices").WhereEq("id", invoice.ID).Update(ctx, db.Values{
			"integration_name":       integration.Name,
			"integration_date_from": integration.DateFrom,
			"integration_date_to":   integration.DateTo,
			"integration_active":     integration.Active,
			"integration_hold_value": integration.Hold,
		}); err != nil {
			return err
		}
	}

	return nil
}
