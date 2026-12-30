package services

import (
	"testing"
	"time"

	"app/models"
)

func TestInvoiceStatusUsesUTCMonthBoundaries(t *testing.T) {
	monthEnd := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		now       time.Time
		graceDays int
		want      string
	}{
		{name: "month still in progress", now: monthEnd.Add(-time.Nanosecond), graceDays: 5, want: models.InvoiceStatusProForma},
		{name: "month just ended", now: monthEnd, graceDays: 5, want: models.InvoiceStatusFinal},
		{name: "during grace period", now: monthEnd.AddDate(0, 0, 4), graceDays: 5, want: models.InvoiceStatusFinal},
		{name: "grace period expired", now: monthEnd.AddDate(0, 0, 5), graceDays: 5, want: models.InvoiceStatusPastDue},
		{name: "paid overrides date status", now: monthEnd.AddDate(0, 0, 20), graceDays: 5, want: models.InvoiceStatusPaid},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var paidAt *time.Time
			if test.want == models.InvoiceStatusPaid {
				paid := test.now
				paidAt = &paid
			}
			got, err := invoiceStatus("2026-12", paidAt, test.now, test.graceDays)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("invoiceStatus() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestInvoiceStatusRejectsInvalidMonth(t *testing.T) {
	_, err := invoiceStatus("2026-13", nil, time.Now().UTC(), 5)
	if err == nil {
		t.Fatal("expected invalid billing month error")
	}
}
