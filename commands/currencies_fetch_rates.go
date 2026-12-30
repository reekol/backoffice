package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/models"
)

type FetchCurrencyRates struct{}

type currencyAPIResponse struct {
	Meta struct {
		BaseCurrency  string `json:"base_currency"`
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
	return "Fetch exchange rates using the Currency API settings"
}

func (*FetchCurrencyRates) Run(ctx context.Context, c *console.Console) error {
	baseCurrency, err := currencySetting(ctx, "CurrencyApiBaseCurrency")
	if err != nil {
		return err
	}
	baseCurrency = strings.ToUpper(strings.TrimSpace(baseCurrency))
	if len(baseCurrency) != 3 {
		return fmt.Errorf("setting CurrencyApiBaseCurrency must contain a three-letter currency code")
	}

	endpoint, err := currencySetting(ctx, "CurrencyApiEndpoint")
	if err != nil {
		return err
	}
	parsedEndpoint, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || parsedEndpoint.Scheme == "" || parsedEndpoint.Host == "" || (parsedEndpoint.Scheme != "https" && parsedEndpoint.Scheme != "http") {
		return fmt.Errorf("setting CurrencyApiEndpoint must be an absolute HTTP or HTTPS URL")
	}

	apiKey, err := currencySetting(ctx, "CurrencyApiKey")
	if err != nil {
		return err
	}

	params := parsedEndpoint.Query()
	params.Set("base_currency", baseCurrency)
	parsedEndpoint.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedEndpoint.String(), nil)
	if err != nil {
		return fmt.Errorf("create currency API request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("apikey", apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch currency rates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("currency API returned HTTP %s", resp.Status)
	}

	var result currencyAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode currency API response: %w", err)
	}
	if !strings.EqualFold(result.Meta.BaseCurrency, baseCurrency) {
		return fmt.Errorf("currency API returned base currency %q, expected %s", result.Meta.BaseCurrency, baseCurrency)
	}
	if len(result.Data) == 0 {
		return fmt.Errorf("currency API returned no exchange rates")
	}

	rateTime, err := time.Parse(time.RFC3339, result.Meta.LastUpdatedAt)
	if err != nil {
		return fmt.Errorf("parse currency API update time %q: %w", result.Meta.LastUpdatedAt, err)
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
				"conversion_base":  baseCurrency,
				"conversion_time":  rateTime.UTC(),
				"updated_at":       time.Now().UTC(),
			}); err != nil {
			return fmt.Errorf("update %s exchange rate: %w", code, err)
		}
		updated++
	}

	c.Successf("Updated exchange rates for %d currency codes using %s as the base (rates timestamp: %s).", updated, baseCurrency, rateTime.UTC().Format(time.RFC3339))
	return nil
}

// currencySetting reads a required setting from the admin-managed settings table.
func currencySetting(ctx context.Context, name string) (string, error) {
	settings, err := db.Table("settings").WhereEq("name", name).Get[models.Setting](ctx)
	if err != nil {
		return "", fmt.Errorf("read setting %s: %w", name, err)
	}
	if len(settings) == 0 || strings.TrimSpace(settings[0].Value) == "" {
		return "", fmt.Errorf("required setting %s is missing or empty", name)
	}
	return strings.TrimSpace(settings[0].Value), nil
}
