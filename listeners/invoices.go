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
	monthStart := time.Date(statDate.Year(), statDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	month := monthStart.Format("2006-01")

	invoices, err := model.Query[models.Invoice]().
		WhereEq("integration_id", *stats.IntegrationID).
		WhereEq("month", month).
		Limit(1).
		Get(ctx)
	if err != nil {
		return err
	}

	if len(invoices) == 0 {
		id, err := ulid.New(statDate)
		if err != nil {
			return err
		}
		invoice := models.Invoice{
			ULID:          id,
			IntegrationID: *stats.IntegrationID,
			Month:         month,
			CreatedAt:     statDate,
			UpdatedAt:     statDate,
		}
		// OnInvoiceCreated also attaches all Stats for this integration/month.
		return model.Create(ctx, &invoice)
	}

	invoice := invoices[0]
	invoice.UpdatedAt = statDate
	if err := model.Save(ctx, &invoice); err != nil {
		return err
	}

	if stats.InvoiceID != nil && *stats.InvoiceID == invoice.ID {
		return nil
	}

	stats.InvoiceID = &invoice.ID
	return model.Save(ctx, &stats)
}

// OnInvoiceCreated assigns a ULID and attaches any existing monthly Stats to
// invoices created through any model workflow, including the admin resource.
func OnInvoiceCreated(ctx context.Context, event model.Created[models.Invoice]) error {
	invoice := event.Model
	if invoice.ULID == "" {
		id, err := ulid.New(time.Now().UTC())
		if err != nil {
			return err
		}
		invoice.ULID = id
		if err := model.Save(ctx, &invoice); err != nil {
			return err
		}
	}

	monthStart, err := time.ParseInLocation("2006-01", invoice.Month, time.UTC)
	if err != nil {
		return err
	}
	monthEnd := monthStart.AddDate(0, 1, 0)

	stats, err := model.Query[models.Stats]().
		WhereEq("integration_id", invoice.IntegrationID).
		WhereGe("time", monthStart).
		WhereLt("time", monthEnd).
		Get(ctx)
	if err != nil {
		return err
	}

	for i := range stats {
		if stats[i].InvoiceID != nil && *stats[i].InvoiceID == invoice.ID {
			continue
		}
		stats[i].InvoiceID = &invoice.ID
		if err := model.Save(ctx, &stats[i]); err != nil {
			return err
		}
	}
	return nil
}
