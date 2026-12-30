package services

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func InvoiceStatusTick() laravel.Tick {
	lastRunDate := ""

	return trackedTick(laravel.Tick{
		Name:  "invoice-status-midnight",
		Every: time.Second,
		Run: func(ctx context.Context) error {
			now := date.Now(ctx).UTC()
			if now.Hour() != 0 || now.Minute() != 0 {
				return nil
			}

			runDate := now.Format("2006-01-02")
			if runDate == lastRunDate {
				return nil
			}

			if err := UpdateInvoiceStatuses(ctx, now); err != nil {
				return err
			}
			lastRunDate = runDate
			return nil
		},
	}, "Checks every second; reconciles invoice statuses once during the first minute of each UTC day. PaidAt always takes precedence.")
}

func UpdateInvoiceStatuses(ctx context.Context, now time.Time) error {
	pastDueDays, err := invoicePastDuePeriodDays(ctx)
	if err != nil {
		return err
	}

	invoices, err := model.Query[models.Invoice]().Get(ctx)
	if err != nil {
		return fmt.Errorf("load invoices for status update: %w", err)
	}

	now = now.UTC()
	for i := range invoices {
		invoice := &invoices[i]
		status := models.InvoiceStatusPaid
		if invoice.PaidAt == nil {
			monthStart, err := time.ParseInLocation("2006-01", invoice.Month, time.UTC)
			if err != nil {
				slog.WarnContext(ctx, "Skipping invoice with invalid billing month", "invoice_id", invoice.ID, "month", invoice.Month, "error", err)
				continue
			}

			monthEnd := monthStart.AddDate(0, 1, 0)
			switch {
			case now.Before(monthEnd):
				status = models.InvoiceStatusProForma
			case now.Before(monthEnd.AddDate(0, 0, pastDueDays)):
				status = models.InvoiceStatusFinal
			default:
				status = models.InvoiceStatusPastDue
			}
		}

		if invoice.Status == status {
			continue
		}

		invoice.Status = status
		invoice.UpdatedAt = now
		if err := model.Save(ctx, invoice); err != nil {
			return fmt.Errorf("update invoice %d status: %w", invoice.ID, err)
		}
	}

	return nil
}

func invoicePastDuePeriodDays(ctx context.Context) (int, error) {
	settings, err := db.Table("settings").
		WhereEq("name", "InvoicesPastDuePeriodDays").
		Limit(1).
		Get[models.Setting](ctx)
	if err != nil {
		return 0, fmt.Errorf("read InvoicesPastDuePeriodDays setting: %w", err)
	}
	if len(settings) == 0 || strings.TrimSpace(settings[0].Value) == "" {
		return 0, nil
	}

	days, err := strconv.Atoi(strings.TrimSpace(settings[0].Value))
	if err != nil || days < 0 {
		return 0, fmt.Errorf("setting InvoicesPastDuePeriodDays must be a non-negative integer")
	}
	return days, nil
}
