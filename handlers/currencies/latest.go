package currencies

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type rate struct {
	Code  string  `json:"code"`
	Value float64 `json:"value"`
}

type latestResponse struct {
	Meta struct {
		LastUpdatedAt string `json:"last_updated_at"`
		BaseCurrency  string `json:"base_currency"`
	} `json:"meta"`
	Data map[string]rate `json:"data"`
}

// Latest returns the stored currency rates in currencyapi.com v3 /latest format.
// Rates are stored relative to EUR; other requested base currencies are derived
// by dividing each EUR rate by the requested base currency's EUR rate.
func Latest(r *web.Request) *web.Response {
	base := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("base_currency")))
	if base == "" {
		base = "EUR"
	}
	if len(base) != 3 || !asciiLetters(base) {
		return jsonError(http.StatusBadRequest, "base_currency must be a three-letter currency code")
	}

	currencies, err := model.Query[models.Currency]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rates := make(map[string]float64, len(currencies))
	known := make(map[string]bool, len(currencies))
	updatedAt := time.Time{}
	for _, currency := range currencies {
		code := strings.ToUpper(strings.TrimSpace(currency.AlphabeticCode))
		if code == "" {
			continue
		}
		known[code] = true
		if currency.ConversionRatio == nil {
			continue
		}
		if previous, ok := rates[code]; !ok || (currency.ConversionTime != nil && currency.ConversionTime.After(updatedAt)) {
			rates[code] = *currency.ConversionRatio
		}
		if currency.ConversionTime != nil && currency.ConversionTime.After(updatedAt) {
			updatedAt = *currency.ConversionTime
		}
	}

	if !known[base] {
		return jsonError(http.StatusBadRequest, "unsupported base_currency")
	}

	baseRate := 1.0
	if base != "EUR" {
		var ok bool
		baseRate, ok = rates[base]
		if !ok || baseRate <= 0 {
			return jsonError(http.StatusBadRequest, "exchange rate unavailable for base_currency")
		}
	}

	data := make(map[string]rate, len(rates)+1)
	data[base] = rate{Code: base, Value: 1}
	for code, eurRate := range rates {
		if code == base || eurRate <= 0 {
			continue
		}
		data[code] = rate{Code: code, Value: eurRate / baseRate}
	}

	// Keep the response stable for clients that compare serialized payloads.
	codes := make([]string, 0, len(data))
	for code := range data {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	orderedData := make(map[string]rate, len(data))
	for _, code := range codes {
		orderedData[code] = data[code]
	}

	var response latestResponse
	response.Meta.BaseCurrency = base
	if !updatedAt.IsZero() {
		response.Meta.LastUpdatedAt = updatedAt.UTC().Format(time.RFC3339)
	}
	response.Data = orderedData
	return web.JSON(response)
}

func asciiLetters(value string) bool {
	for _, char := range value {
		if char < 'A' || char > 'Z' {
			return false
		}
	}
	return true
}

func jsonError(status int, message string) *web.Response {
	return web.Fail(&web.Error{Status: status, Message: message})
}
