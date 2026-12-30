package listeners

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/realtime"
	"app/services"
	"app/ulid"
)

// ensureInvoiceForStats creates or updates the invoice for a Stats
// integration/month pair through the Invoice model lifecycle. Existing payment
// state and ULID are preserved.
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
		return model.Create(ctx, &invoice)
	}

	invoice := invoices[0]
	invoice.UpdatedAt = statDate
	return model.Save(ctx, &invoice)
}

// OnInvoiceCreated assigns a ULID to invoices created through any model
// workflow, including the admin resource.
func OnInvoiceCreated(ctx context.Context, event model.Created[models.Invoice]) error {
	invoice := event.Model
	changed := false

	if invoice.ULID == "" {
		id, err := ulid.New(date.Now(ctx).UTC())
		if err != nil {
			return err
		}
		invoice.ULID = id
		changed = true
	}
	status, err := services.InvoiceStatus(ctx, invoice.Month, invoice.PaidAt, time.Now().UTC())
	if err != nil {
		return err
	}
	if invoice.Status != status {
		invoice.Status = status
		changed = true
	}

	realtime.Publish("invoices", "created")
	if changed {
		return model.Save(ctx, &invoice)
	}
	return nil
}

func OnInvoiceUpdated(ctx context.Context, event model.Updated[models.Invoice]) error {
	invoice := event.Model
	if invoice.PaidAt != nil && invoice.Status != models.InvoiceStatusPaid {
		invoice.Status = models.InvoiceStatusPaid
		return model.Save(ctx, &invoice)
	}

	realtime.Publish("invoices", "updated")
	return nil
}
