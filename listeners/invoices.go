package listeners

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
)

// ensureInvoiceForStats creates or updates the invoice for a Stats
// integration/month pair through the Invoice model lifecycle. Existing payment
// state is preserved.
func ensureInvoiceForStats(ctx context.Context, stats models.Stats) error {
	if stats.IntegrationID == nil || *stats.IntegrationID <= 0 || stats.Time.IsZero() {
		return nil
	}

	statDate := stats.Time.UTC()
	month := time.Date(statDate.Year(), statDate.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")

	invoices, err := model.Query[models.Invoice]().
		WhereEq("integration_id", *stats.IntegrationID).
		WhereEq("month", month).
		Limit(1).
		Get(ctx)
	if err != nil {
		return err
	}

	if len(invoices) == 0 {
		invoice := models.Invoice{
			IntegrationID: *stats.IntegrationID,
			Month:         month,
			CreatedAt:     statDate,
			UpdatedAt:     statDate,
		}
		return model.Create(ctx, &invoice)
	}

	invoice := invoices[0]
	invoice.UpdatedAt = statDate
	return model.Save(ctx, &invoice)
}
