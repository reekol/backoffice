package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addStatsInvoiceID links each monthly Stats row to its owning invoice so the
// admin HasMany relation can use the invoice's primary key.
func addStatsInvoiceID(ctx context.Context) error {
	if err := schema.Alter(ctx, "stats", func(table *schema.Blueprint) {
		table.ForeignID("invoice_id").Nullable().References("invoices").NullOnDelete()
	}); err != nil {
		return err
	}

	type invoiceRow struct {
		ID            int64  `db:"id"`
		IntegrationID int64  `db:"integration_id"`
		Month         string `db:"month"`
	}
	type statRow struct {
		ID            int64     `db:"id"`
		IntegrationID *int64    `db:"integration_id"`
		Time          time.Time `db:"time"`
	}
	invoices, err := db.Table("invoices").Select("id", "integration_id", "month").Get[invoiceRow](ctx)
	if err != nil {
		return err
	}
	stats, err := db.Table("stats").Select("id", "integration_id", "time").Get[statRow](ctx)
	if err != nil {
		return err
	}

	for _, invoice := range invoices {
		start, err := time.ParseInLocation("2006-01", invoice.Month, time.UTC)
		if err != nil {
			continue
		}
		end := start.AddDate(0, 1, 0)
		for _, stat := range stats {
			if stat.IntegrationID == nil || *stat.IntegrationID != invoice.IntegrationID {
				continue
			}
			at := stat.Time.UTC()
			if at.Before(start) || !at.Before(end) {
				continue
			}
			if _, err := db.Table("stats").WhereEq("id", stat.ID).Update(ctx, db.Values{
				"invoice_id": invoice.ID,
			}); err != nil {
				return err
			}
		}
	}

	// Older application versions could insert an empty string despite the
	// database default. Normalize those rows; the status tick will reconcile
	// older billing periods to Final or Past Due.
	blankInvoices, err := db.Table("invoices").WhereEq("status", "").Get[invoiceRow](ctx)
	if err != nil {
		return err
	}
	for _, invoice := range blankInvoices {
		if _, err := db.Table("invoices").WhereEq("id", invoice.ID).Update(ctx, db.Values{
			"status": "Pro forma",
		}); err != nil {
			return err
		}
	}
	return nil
}
