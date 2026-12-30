package listeners

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/ulid"
)

// ensureInvoiceForStats creates or updates the invoice for a Stats
// integration/month pair and attaches the Stats row to that invoice.
// Existing payment state and ULID are preserved.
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

	var invoice models.Invoice
	if len(invoices) == 0 {
		id, err := ulid.New(statDate)
		if err != nil {
			return err
		}
		invoice = models.Invoice{
			ULID:          id,
			IntegrationID: *stats.IntegrationID,
			Month:         month,
			CreatedAt:     statDate,
			UpdatedAt:     statDate,
		}
		if err := model.Create(ctx, &invoice); err != nil {
			return err
		}
	} else {
		invoice = invoices[0]
		invoice.UpdatedAt = statDate
		if err := model.Save(ctx, &invoice); err != nil {
			return err
		}
	}

	if stats.InvoiceID != nil && *stats.InvoiceID == invoice.ID {
		return nil
	}

	stats.InvoiceID = &invoice.ID
	return model.Save(ctx, &stats)
}

// OnInvoiceCreated assigns a ULID to invoices created through any model
// workflow, including the admin resource.
func OnInvoiceCreated(ctx context.Context, event model.Created[models.Invoice]) error {
	invoice := event.Model
	if invoice.ULID != "" {
		return nil
	}
	id, err := ulid.New(time.Now().UTC())
	if err != nil {
		return err
	}
	invoice.ULID = id
	return model.Save(ctx, &invoice)
}
