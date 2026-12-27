package requests

import (
	"strings"
	"testing"
	"time"
)

func TestNewULID(t *testing.T) {
	first, err := newULID(time.UnixMilli(1_800_000_000_000))
	if err != nil {
		t.Fatal(err)
	}
	second, err := newULID(time.UnixMilli(1_800_000_000_001))
	if err != nil {
		t.Fatal(err)
	}

	if len(first) != 26 || len(second) != 26 {
		t.Fatalf("ULID length: got %d and %d, want 26", len(first), len(second))
	}
	if first[0] > '7' || second[0] > '7' {
		t.Fatalf("ULID exceeds 128-bit encoding range: %q, %q", first, second)
	}
	if first >= second {
		t.Fatalf("ULIDs should sort by timestamp: %q >= %q", first, second)
	}

	const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	for _, id := range []string{first, second} {
		for _, char := range id {
			if !strings.ContainsRune(alphabet, char) {
				t.Fatalf("invalid ULID character %q in %q", char, id)
			}
		}
	}
}
