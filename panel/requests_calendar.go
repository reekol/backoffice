package panel

import (
	"time"

	"github.com/tungstengo/tungsten/admin"
	"go.laravel.com/web"
)

type requestsCalendarDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

func requestsCalendarData(r *web.Request) (any, error) {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	nextMonth := monthStart.AddDate(0, 1, 0)

	totals, err := admin.Totals(r, "requests", admin.TotalsQuery{
		By:    "timestamp",
		Every: "day",
		Where: []admin.Where{
			{Column: "timestamp", Op: ">=", Text: monthStart.Format("2006-01-02")},
			{Column: "timestamp", Op: "<", Text: nextMonth.Format("2006-01-02")},
		},
		Limit: 31,
	})
	if err != nil {
		return nil, err
	}

	days := make([]requestsCalendarDay, 0, len(totals.Groups))
	for _, group := range totals.Groups {
		days = append(days, requestsCalendarDay{Date: group.Text, Count: group.Count})
	}

	return map[string]any{
		"month":         monthStart.Format("January 2006"),
		"month_key":     monthStart.Format("2006-01"),
		"first_weekday": int(monthStart.Weekday()),
		"days_in_month": nextMonth.AddDate(0, 0, -1).Day(),
		"days":          days,
	}, nil
}
