package ulid

import (
	"testing"
	"time"
)

func TestNewReturnsUniqueCanonicalULIDs(t *testing.T) {
	now := time.Date(2026, time.December, 30, 12, 0, 0, 0, time.UTC)
	first, err := New(now)
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(now)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 26 || len(second) != 26 {
		t.Fatalf("ULID lengths = %d and %d, want 26", len(first), len(second))
	}
	if first == second {
		t.Fatal("generated ULIDs are not unique")
	}
	if first[0] > '7' || second[0] > '7' {
		t.Fatalf("ULID exceeds 128-bit encoding range: %q, %q", first, second)
	}
}
