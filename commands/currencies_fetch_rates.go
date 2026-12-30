package commands

import (
	"context"

	"go.laravel.com/console"

	"app/services"
)

type FetchCurrencyRates struct{}

func (*FetchCurrencyRates) Name() string {
	return "currencies:fetch-rates"
}

func (*FetchCurrencyRates) Description() string {
	return "Fetch exchange rates using the Currency API settings"
}

func (*FetchCurrencyRates) Run(ctx context.Context, c *console.Console) error {
	result, err := services.FetchCurrencyRates(ctx)
	if err != nil {
		return err
	}

	c.Successf("Updated exchange rates for %d currency codes using %s as the base (rates timestamp: %s).",
		result.Updated, result.BaseCurrency, result.RateTime.Format("2006-01-02T15:04:05Z07:00"))
	return nil
}
