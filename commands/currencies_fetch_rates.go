package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

const currencyAPILatestURL = "https://api.currencyapi.com/v3/latest"

type FetchCurrencyRates struct{}

type currencyAPIResponse struct {
	Meta struct {
		BaseCurrency string `json:"base_currency"`
		LastUpdatedAt string `json:"last_updated_at"`
	} `json:"meta"`
	Data map[string]struct {
		Value float64 `json:"value"`
	} `json:"data"`
}

func (*FetchCurrencyRates) Name() string {
	return "currencies:fetch-rates"
}

func (*FetchCurrencyRates) Description() string {
	return "Fetch EUR-based exchange rates from currencyapi.com"
}

func (*FetchCurrencyRates) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "API_TOKEN", Description: "currencyapi.com API token", Required: true},
	}
}

func (*FetchCurrencyRates) Run(ctx context.Context, c *console.Console) error {
	if len(c.Args) == 0 || strings.TrimSpace(c.Args[0]) == "" {
		return fmt.Errorf("currencyapi.com API token is required")
	}

	params := url.Values{}
	params.Set("base_currency", "EUR")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, currencyAPILatestURL+"?"+params.Encode(), nil)
	if err != nil {
		return fmt.Errorf("create currencyapi.com request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("apikey", strings.TrimSpace(c.Args[0]))

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch currencyapi.com rates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("currencyapi.com returned HTTP %s", resp.Status)
	}

	var result currencyAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode currencyapi.com response: %w", err)
	}
	if !strings.EqualFold(result.Meta.BaseCurrency, "EUR") {
		return fmt.Errorf("currencyapi.com returned base currency %q, expected EUR", result.Meta.BaseCurrency)
	}
	if len(result.Data) == 0 {
		return fmt.Errorf("currencyapi.com returned no exchange rates")
	}

	rateTime, err := time.Parse(time.RFC3339, result.Meta.LastUpdatedAt)
	if err != nil {
		return fmt.Errorf("parse currencyapi.com update time %q: %w", result.Meta.LastUpdatedAt, err)
	}

	updated := 0
	for code, rate := range result.Data {
		code = strings.ToUpper(strings.TrimSpace(code))
		if code == "" {
			continue
		}
		if _, err := db.Table("currencies").
			WhereEq("alphabetic_code", code).
			Update(ctx, db.Values{
				"conversion_ratio": rate.Value,
				"conversion_base":  "EUR",
				"conversion_time":  rateTime.UTC(),
				"updated_at":       time.Now().UTC(),
			}); err != nil {
			return fmt.Errorf("update %s exchange rate: %w", code, err)
		}
		updated++
	}

	c.Successf("Updated exchange rates for %d currency codes using EUR as the base (rates timestamp: %s).", updated, rateTime.UTC().Format(time.RFC3339))
	return nil
}
