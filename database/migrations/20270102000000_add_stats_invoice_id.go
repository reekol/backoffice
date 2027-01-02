package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

func addStatsInvoiceID(ctx context.Context) error {
	if err := schema.Alter(ctx, "stats", func(table *schema.Blueprint) {
		table.ForeignID("invoice_id").Nullable().References("invoices").NullOnDelete()
	}); err != nil {
		return err
	}

	invoices, err := model.Query[models.Invoice]().Get(ctx)
	if err != nil {
		return err
	}
	for _, invoice := range invoices {
		start, err := time.ParseInLocation("2006-01", invoice.Month, time.UTC)
		if err != nil {
			return err
		}
		end := start.AddDate(0, 1, 0)
		stats, err := model.Query[models.Stats]().
			WhereEq("integration_id", invoice.IntegrationID).
			Get(ctx)
		if err != nil {
			return err
		}
		for _, stat := range stats {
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
	return nil
}
