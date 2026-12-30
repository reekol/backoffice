package services

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func InvoiceStatus(ctx context.Context, month string, paidAt *time.Time, now time.Time) (string, error) {
	if paidAt != nil {
		return models.InvoiceStatusPaid, nil
	}
	graceDays, err := invoicePastDuePeriodDays(ctx)
	if err != nil {
		return "", err
	}
	return invoiceStatus(month, paidAt, now.UTC(), graceDays)
}

func UpdateInvoiceStatuses(ctx context.Context) (int, error) {
	now := date.Now(ctx).UTC()
	graceDays, err := invoicePastDuePeriodDays(ctx)
	if err != nil {
		return 0, err
	}

	invoices, err := model.Query[models.Invoice]().Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("load invoices: %w", err)
	}

	updated := 0
	for i := range invoices {
		status, err := invoiceStatus(invoices[i].Month, invoices[i].PaidAt, now, graceDays)
		if err != nil {
			return updated, fmt.Errorf("calculate status for invoice %s: %w", invoices[i].ULID, err)
		}
		if invoices[i].Status == status {
			continue
		}

		invoices[i].Status = status
		invoices[i].UpdatedAt = now
		if err := model.Save(ctx, &invoices[i]); err != nil {
			return updated, fmt.Errorf("update invoice %s status: %w", invoices[i].ULID, err)
		}
		updated++
	}

	return updated, nil
}

func invoiceStatus(month string, paidAt *time.Time, now time.Time, graceDays int) (string, error) {
	if paidAt != nil {
		return models.InvoiceStatusPaid, nil
	}

	start, err := time.ParseInLocation("2006-01", month, time.UTC)
	if err != nil {
		return "", fmt.Errorf("invalid billing month %q: %w", month, err)
	}

	monthEnd := start.AddDate(0, 1, 0)
	if now.Before(monthEnd) {
		return models.InvoiceStatusProForma, nil
	}
	if now.Before(monthEnd.AddDate(0, 0, graceDays)) {
		return models.InvoiceStatusFinal, nil
	}
	return models.InvoiceStatusPastDue, nil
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
