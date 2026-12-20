package handler

import (
	"hash/crc32"
	"strings"
	"testing"
	"time"
)

func TestBuildRequestULID(t *testing.T) {
	base := "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	tests := []struct {
		name    string
		payload string
		want    string
		wantErr bool
	}{
		{name: "without payload ULID", payload: `{"event":"created"}`, want: base, wantBet: "0", wantWin: "0"},
		{name: "compound ULID", payload: `{"ulid":"01BX5ZZKBKACTAV9WEVGEMMVRZ","event":"created"}`, want: base + ".01BX5ZZKBKACTAV9WEVGEMMVRZ", wantBet: "0", wantWin: "0"},
		{name: "empty payload ULID", payload: `{"ulid":"  "}`, want: base, wantBet: "0", wantWin: "0"},
		{name: "non object JSON", payload: `[]`, want: base, wantBet: "0", wantWin: "0"},
		{name: "non string payload ULID", payload: `{"ulid":123}`, wantErr: true, wantBet: "0", wantWin: "0"},
		{name: "compound value too long", payload: `{"ulid":"` + strings.Repeat("x", 230) + `"}`, wantErr: true, wantBet: "0", wantWin: "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildRequestULID(base, []byte(tt.payload))
			if (err != nil) != tt.wantErr {
				t.Fatalf("buildRequestULID() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("buildRequestULID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildEndpointCRC32(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    uint32
		wantErr bool
	}{
		{name: "endpoint present", payload: `{"endpoint":"/api/users"}`, want: crc32.ChecksumIEEE([]byte("/api/users")), wantBet: "0", wantWin: "0"},
		{name: "endpoint absent", payload: `{"event":"created"}`, want: 0, wantBet: "0", wantWin: "0"},
		{name: "empty endpoint", payload: `{"endpoint":""}`, want: 0, wantBet: "0", wantWin: "0"},
		{name: "non object JSON", payload: `[]`, want: 0, wantBet: "0", wantWin: "0"},
		{name: "non string endpoint", payload: `{"endpoint":123}`, wantErr: true, wantBet: "0", wantWin: "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildEndpointCRC32([]byte(tt.payload))
			if (err != nil) != tt.wantErr {
				t.Fatalf("buildEndpointCRC32() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("buildEndpointCRC32() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestBuildStat(t *testing.T) {
	endpointCRC := crc32.ChecksumIEEE([]byte("/game/spin"))
	tests := []struct {
		name         string
		payload      string
		wantName     string
		wantDeposit  string
		wantWithdraw string
		wantBet      string
		wantWin      string
	}{
		{name: "numeric status one and JSON numbers", payload: `{"status":1,"state":{"engine":{"id":"engine-1","game":{"total_bet":100,"total_win":95}}},"deposit_eur":12.50,"withdraw_eur":3.25}`, wantName: "engine-1", wantDeposit: "12.5", wantWithdraw: "3.25", wantBet: "100", wantWin: "95"},
		{name: "numeric status one and numeric EUR strings", payload: `{"status":1,"deposit_eur":"12.50","withdraw_eur":"3.2500"}`, wantDeposit: "12.5", wantWithdraw: "3.25", wantBet: "0", wantWin: "0"},
		{name: "example converted withdrawal", payload: `{"status":1,"state":{"engine":{"id":"GGameName"}},"withdraw":"10","withdraw_eur":"0.1306738437"}`, wantName: "GGameName", wantDeposit: "0", wantWithdraw: "0.1306738437", wantBet: "0", wantWin: "0"},
		{name: "large exact amounts", payload: `{"status":1,"deposit_eur":"123456789012345678901234567890.1234567890123456789"}`, wantDeposit: "123456789012345678901234567890.1234567890123456789", wantBet: "0", wantWin: "0"},
		{name: "missing values default to zero", payload: `{"status":1}`, wantDeposit: "0", wantWithdraw: "0", wantBet: "0", wantWin: "0"},
		{name: "malformed optional values are ignored", payload: `{"status":1,"deposit_eur":"not-money","withdraw_eur":null}`, wantDeposit: "0", wantWithdraw: "0", wantBet: "0", wantWin: "0"},
		{name: "unexpected engine id type is ignored", payload: `{"status":1,"state":{"engine":{"id":42}}}`, wantDeposit: "0", wantWithdraw: "0", wantBet: "0", wantWin: "0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildStat([]byte(tt.payload), endpointCRC, time.Date(2026, 12, 19, 23, 0, 0, 0, time.UTC))
			if err != nil {
				t.Fatalf("buildStat() error = %v", err)
			}
			if got == nil || got.EndpointCrc32 != endpointCRC || got.Period != "2026-12" || got.Name != tt.wantName || got.Deposits != tt.wantDeposit || got.Withdrawals != tt.wantWithdraw || got.TotalBet != tt.wantBet || got.TotalWin != tt.wantWin || got.Count != 0 {
				t.Fatalf("buildStat() = %+v", got)
			}
		})
	}
}

func TestBuildStatOnlyCountsNumericStatusOne(t *testing.T) {
	endpointCRC := crc32.ChecksumIEEE([]byte("/game/spin"))
	for _, payload := range []string{
		`{"status":0,"deposit_eur":"10","withdraw_eur":"20"}`,
		`{"status":"1","deposit_eur":"10","withdraw_eur":"20"}`,
		`{"status":"0","deposit_eur":"10","withdraw_eur":"20"}`,
		`{"status":-1,"deposit_eur":"10"}`,
		`{"status":2,"deposit_eur":"10"}`,
		`{"deposit_eur":"10"}`,
	} {
		t.Run(payload, func(t *testing.T) {
			got, err := buildStat([]byte(payload), endpointCRC, time.Date(2026, 12, 19, 23, 0, 0, 0, time.UTC))
			if err != nil {
				t.Fatalf("buildStat() error = %v", err)
			}
			if got != nil {
				t.Fatalf("buildStat() = %+v, want nil for status other than numeric 1", got)
			}
		})
	}
}

func TestCalculateRTP(t *testing.T) {
	tests := []struct{ win, bet, want string }{
		{"95", "100", "95.00%"},
		{"1", "3", "33.33%"},
		{"0", "10", "0.00%"},
		{"10", "0", "—"},
	}
	for _, tt := range tests {
		if got := calculateRTP(tt.win, tt.bet); got != tt.want {
			t.Errorf("calculateRTP(%q,%q)=%q want %q", tt.win, tt.bet, got, tt.want)
		}
	}
}
