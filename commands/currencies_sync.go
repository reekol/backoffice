package commands

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

const currenciesXMLURL = "https://www.six-group.com/dam/download/financial-information/data-center/iso-currrency/lists/list-one.xml"

type sixCurrencyList struct {
	Entries []sixCurrencyEntry `xml:"CcyTbl>CcyNtry"`
}

type sixCurrencyEntry struct {
	Entity         string `xml:"CtryNm"`
	Name           string `xml:"CcyNm"`
	AlphabeticCode string `xml:"Ccy"`
	NumericCode    string `xml:"CcyNbr"`
	MinorUnit      string `xml:"CcyMnrUnts"`
}

type SyncCurrencies struct{}

func (*SyncCurrencies) Name() string        { return "currencies:sync" }
func (*SyncCurrencies) Description() string { return "Import the current ISO 4217 currency list from SIX" }

func (*SyncCurrencies) Run(ctx context.Context, c *console.Console) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, currenciesXMLURL, nil)
	if err != nil {
		return fmt.Errorf("create SIX currency list request: %w", err)
	}
	req.Header.Set("Accept", "application/xml")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download SIX currency list: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download SIX currency list: unexpected HTTP status %s", resp.Status)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return fmt.Errorf("read SIX currency list: %w", err)
	}

	var list sixCurrencyList
	if err := xml.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("parse SIX currency list XML: %w", err)
	}
	if len(list.Entries) == 0 {
		return fmt.Errorf("SIX currency list contains no entries")
	}

	now := time.Now().UTC()
	values := make([]db.Values, 0, len(list.Entries))
	for _, entry := range list.Entries {
		code := strings.ToUpper(strings.TrimSpace(entry.AlphabeticCode))
		if code == "" {
			continue
		}
		values = append(values, db.Values{
			"entity":          strings.TrimSpace(entry.Entity),
			"name":            strings.TrimSpace(entry.Name),
			"alphabetic_code": code,
			"numeric_code":    strings.TrimSpace(entry.NumericCode),
			"minor_unit":      strings.TrimSpace(entry.MinorUnit),
			"created_at":      now,
			"updated_at":      now,
		})
	}

	if len(values) == 0 {
		return fmt.Errorf("SIX currency list contains no entries with alphabetic currency codes")
	}

	const batchSize = 100
	for start := 0; start < len(values); start += batchSize {
		end := start + batchSize
		if end > len(values) {
			end = len(values)
		}
		if _, err := db.Table("currencies").Upsert(
			ctx,
			values[start:end],
			[]string{"entity", "alphabetic_code", "numeric_code"},
			[]string{"entity", "name", "numeric_code", "minor_unit", "updated_at"},
		); err != nil {
			return fmt.Errorf("store SIX currency entries: %w", err)
		}
	}

	c.Successf("Imported %d currency entries from SIX.", len(values))
	return nil
}
