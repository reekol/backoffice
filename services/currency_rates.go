package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/models"
)

func CurrencyRateFetchTick() laravel.Tick {
	lastFetch := time.Now()
	var lastFetchMu sync.RWMutex
	lastConfigError := ""

	return trackedTick(laravel.Tick{
		Name:  "currency-rate-fetch",
		Every: time.Second,
		Run: func(ctx context.Context) error {
			value, err := currencySetting(ctx, "CurrencyApiUpdateIntervalSec")
			if err != nil {
				if lastConfigError != err.Error() {
					slog.ErrorContext(ctx, "Automatic currency rate fetching is disabled", "error", err)
					lastConfigError = err.Error()
				}
				return nil
			}

			seconds, err := strconv.ParseInt(value, 10, 64)
			if err != nil || seconds <= 0 || seconds > int64((1<<63-1)/int64(time.Second)) {
				err = fmt.Errorf("setting CurrencyApiUpdateIntervalSec must be a positive number of seconds")
				if lastConfigError != err.Error() {
					slog.ErrorContext(ctx, "Automatic currency rate fetching is disabled", "error", err)
					lastConfigError = err.Error()
				}
				return nil
			}
			lastConfigError = ""

			interval := time.Duration(seconds) * time.Second
			lastFetchMu.RLock()
			lastFetchAt := lastFetch
			lastFetchMu.RUnlock()
			if time.Since(lastFetchAt) < interval {
				return nil
			}

			lastFetchMu.Lock()
			lastFetch = time.Now()
			lastFetchMu.Unlock()

			MarkTickExecutionStarted(ctx, "currency-rate-fetch")
			defer MarkTickExecutionFinished("currency-rate-fetch")
			if _, err := FetchCurrencyRates(ctx); err != nil {
				return fmt.Errorf("automatically fetch currency rates: %w", err)
			}
			return nil
		},
	}, "Checks every second; fetches rates at CurrencyApiUpdateIntervalSec. Requires CurrencyApiEndpoint, CurrencyApiBaseCurrency and CurrencyApiKey; missing or invalid settings disable fetching.",
		func(ctx context.Context, now time.Time) *time.Time {
			value, err := currencySetting(ctx, "CurrencyApiUpdateIntervalSec")
			if err != nil {
				return nil
			}
			seconds, err := strconv.ParseInt(value, 10, 64)
			if err != nil || seconds <= 0 || seconds > int64((1<<63-1)/int64(time.Second)) {
				return nil
			}
			lastFetchMu.RLock()
			lastFetchAt := lastFetch
			lastFetchMu.RUnlock()
			next := lastFetchAt.Add(time.Duration(seconds) * time.Second)
			return &next
		})
}

type CurrencyRateFetchResult struct {
	Updated      int
	BaseCurrency string
	RateTime     time.Time
}

type currencyAPIResponse struct {
	Meta struct {
		BaseCurrency  string `json:"base_currency"`
		LastUpdatedAt string `json:"last_updated_at"`
	} `json:"meta"`
	Data map[string]struct {
		Value float64 `json:"value"`
	} `json:"data"`
}

func FetchCurrencyRates(ctx context.Context) (CurrencyRateFetchResult, error) {
	baseCurrency, err := currencySetting(ctx, "CurrencyApiBaseCurrency")
	if err != nil {
		return CurrencyRateFetchResult{}, err
	}
	baseCurrency = strings.ToUpper(strings.TrimSpace(baseCurrency))
	if len(baseCurrency) != 3 {
		return CurrencyRateFetchResult{}, fmt.Errorf("setting CurrencyApiBaseCurrency must contain a three-letter currency code")
	}

	endpoint, err := currencySetting(ctx, "CurrencyApiEndpoint")
	if err != nil {
		return CurrencyRateFetchResult{}, err
	}
	parsedEndpoint, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || parsedEndpoint.Scheme == "" || parsedEndpoint.Host == "" || (parsedEndpoint.Scheme != "https" && parsedEndpoint.Scheme != "http") {
		return CurrencyRateFetchResult{}, fmt.Errorf("setting CurrencyApiEndpoint must be an absolute HTTP or HTTPS URL")
	}

	apiKey, err := currencySetting(ctx, "CurrencyApiKey")
	if err != nil {
		return CurrencyRateFetchResult{}, err
	}

	params := parsedEndpoint.Query()
	params.Set("base_currency", baseCurrency)
	parsedEndpoint.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedEndpoint.String(), nil)
	if err != nil {
		return CurrencyRateFetchResult{}, fmt.Errorf("create currency API request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("apikey", apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return CurrencyRateFetchResult{}, fmt.Errorf("fetch currency rates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CurrencyRateFetchResult{}, fmt.Errorf("currency API returned HTTP %s", resp.Status)
	}

	var result currencyAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return CurrencyRateFetchResult{}, fmt.Errorf("decode currency API response: %w", err)
	}
	if !strings.EqualFold(result.Meta.BaseCurrency, baseCurrency) {
		return CurrencyRateFetchResult{}, fmt.Errorf("currency API returned base currency %q, expected %s", result.Meta.BaseCurrency, baseCurrency)
	}
	if len(result.Data) == 0 {
		return CurrencyRateFetchResult{}, fmt.Errorf("currency API returned no exchange rates")
	}

	rateTime, err := time.Parse(time.RFC3339, result.Meta.LastUpdatedAt)
	if err != nil {
		return CurrencyRateFetchResult{}, fmt.Errorf("parse currency API update time %q: %w", result.Meta.LastUpdatedAt, err)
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
			return CurrencyRateFetchResult{}, fmt.Errorf("update %s exchange rate: %w", code, err)
		}
		updated++
	}

	return CurrencyRateFetchResult{
		Updated:      updated,
		BaseCurrency: baseCurrency,
		RateTime:     rateTime.UTC(),
	}, nil
}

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
