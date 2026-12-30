package listeners

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/models"
)

// ensureInvoiceForStats creates the invoice for a Stats integration/month pair.
// On conflict it refreshes updated_at without changing the invoice payment state.
func ensureInvoiceForStats(ctx context.Context, stats models.Stats) error {
	if stats.IntegrationID == nil || *stats.IntegrationID <= 0 || stats.Time.IsZero() {
		return nil
	}

	month := time.Date(stats.Time.UTC().Year(), stats.Time.UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
	now := time.Now().UTC()

	_, err := db.Table("invoices").UpsertSet(ctx,
		[]db.Values{{
			"integration_id": *stats.IntegrationID,
			"month":          month.Format("2006-01"),
			"created_at":     now,
			"updated_at":     now,
		}},
		[]string{"integration_id", "month"},
		db.Values{"updated_at": db.Excluded("updated_at")},
	)
	return err
}
