package migrations

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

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
		ID            int64      `db:"id"`
		IntegrationID *int64     `db:"integration_id"`
		Time          time.Time  `db:"time"`
	}

	invoices, err := db.Table("invoices").Select("id", "integration_id", "month").Get[invoiceRow](ctx)
	if err != nil {
		return err
	}
	invoiceIDs := make(map[string]int64, len(invoices))
	for _, invoice := range invoices {
		invoiceIDs[fmt.Sprintf("%d:%s", invoice.IntegrationID, invoice.Month)] = invoice.ID
	}

	stats, err := db.Table("stats").Select("id", "integration_id", "time").Get[statRow](ctx)
	if err != nil {
		return err
	}
	for _, stat := range stats {
		if stat.IntegrationID == nil || *stat.IntegrationID <= 0 || stat.Time.IsZero() {
			continue
		}
		key := fmt.Sprintf("%d:%s", *stat.IntegrationID, stat.Time.UTC().Format("2006-01"))
		invoiceID, ok := invoiceIDs[key]
		if !ok {
			continue
		}
		if _, err := db.Table("stats").WhereEq("id", stat.ID).Update(ctx, db.Values{
			"invoice_id": invoiceID,
		}); err != nil {
			return err
		}
	}

	return nil
}
