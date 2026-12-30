package models

import (
	"testing"
	"time"
)

func TestUserIsActiveAt(t *testing.T) {
	from := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		user User
		at   time.Time
		want bool
	}{
		{name: "disabled regardless of period", user: User{Active: false, ActiveFrom: &from, ActiveTo: &to}, at: from, want: false},
		{name: "before period", user: User{Active: true, ActiveFrom: &from, ActiveTo: &to}, at: from.Add(-time.Second), want: false},
		{name: "period start is inclusive", user: User{Active: true, ActiveFrom: &from, ActiveTo: &to}, at: from, want: true},
		{name: "inside period", user: User{Active: true, ActiveFrom: &from, ActiveTo: &to}, at: from.Add(time.Hour), want: true},
		{name: "period end is inclusive", user: User{Active: true, ActiveFrom: &from, ActiveTo: &to}, at: to, want: true},
		{name: "after period", user: User{Active: true, ActiveFrom: &from, ActiveTo: &to}, at: to.Add(time.Second), want: false},
		{name: "open period", user: User{Active: true}, at: from, want: true},
		{name: "open start", user: User{Active: true, ActiveTo: &to}, at: from, want: true},
		{name: "open end", user: User{Active: true, ActiveFrom: &from}, at: to.Add(time.Hour), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.user.IsActiveAt(tt.at); got != tt.want {
				t.Fatalf("IsActiveAt() = %v, want %v", got, tt.want)
			}
		})
	}
}
