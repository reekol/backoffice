package migrations

import (
	"context"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

type ggrComponents struct {
	deposits    float64
	withdrawals float64
	time        models.Stats
}

func reconcileGGRStats(ctx context.Context) error {
	rows, err := db.Table("stats").Get[models.Stats](ctx)
	if err != nil {
		return err
	}

	components := make(map[string]*ggrComponents)
	for _, row := range rows {
		var base string
		switch {
		case strings.HasSuffix(row.Name, ".eur.deposits"):
			base = strings.TrimSuffix(row.Name, "deposits")
		case strings.HasSuffix(row.Name, ".eur.withdrawals"):
			base = strings.TrimSuffix(row.Name, "withdrawals")
		case strings.HasSuffix(row.Name, ".eur.ggr"):
			base = strings.TrimSuffix(row.Name, "ggr")
		default:
			continue
		}

		component := components[base]
		if component == nil {
			component = &ggrComponents{}
			components[base] = component
		}
		component.time = row
		switch {
		case strings.HasSuffix(row.Name, ".eur.deposits"):
			component.deposits = row.Value
		case strings.HasSuffix(row.Name, ".eur.withdrawals"):
			component.withdrawals = row.Value
		}
	}

	for base, component := range components {
		_, err := db.Table("stats").UpsertSet(ctx,
			[]db.Values{{
				"name":  base + "ggr",
				"value": component.withdrawals - component.deposits,
				"time":  component.time.Time,
			}},
			[]string{"name"},
			db.Values{
				"value": db.Excluded("value"),
				"time":  db.Excluded("time"),
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
