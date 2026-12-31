package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

type invoiceIntegrationSnapshotRow struct {
	ID            int64  `db:"id"`
	IntegrationID int64  `db:"integration_id"`
}

type integrationSnapshotRow struct {
	ID       int64   `db:"id"`
	Name     string  `db:"name"`
	DateFrom string  `db:"date_from"`
	DateTo   string  `db:"date_to"`
	Active   bool    `db:"active"`
	Hold     float64 `db:"hold"`
}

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

	// Use explicit column selection here. The Invoice model already contains
	// StatsSnapshot, but that column is introduced by the following migration.
	invoices, err := db.Table("invoices").Select("id", "integration_id").Get[invoiceIntegrationSnapshotRow](ctx)
	if err != nil {
		return err
	}
	integrations, err := db.Table("integrations").
		Select("id", "name", "date_from", "date_to", "active", "hold").
		Get[integrationSnapshotRow](ctx)
	if err != nil {
		return err
	}
	byID := make(map[int64]integrationSnapshotRow, len(integrations))
	for _, integration := range integrations {
		byID[integration.ID] = integration
	}

	// Existing invoices cannot recover their original integration state. Seed
	// their snapshot from the integration values available at migration time.
	for _, invoice := range invoices {
		integration, ok := byID[invoice.IntegrationID]
		if !ok {
			continue
		}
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
