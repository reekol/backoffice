package ulid

import (
	"crypto/rand"
	"math/big"
	"time"
)

// New returns a canonical 26-character Crockford Base32 ULID.
func New(now time.Time) (string, error) {
	var raw [16]byte
	ms := uint64(now.UnixMilli())
	raw[0] = byte(ms >> 40)
	raw[1] = byte(ms >> 32)
	raw[2] = byte(ms >> 24)
	raw[3] = byte(ms >> 16)
	raw[4] = byte(ms >> 8)
	raw[5] = byte(ms)
	if _, err := rand.Read(raw[6:]); err != nil {
		return "", err
	}

	const alphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	value := new(big.Int).SetBytes(raw[:])
	encoded := make([]byte, 26)
	mask := big.NewInt(31)
	for i := len(encoded) - 1; i >= 0; i-- {
		digit := new(big.Int).And(value, mask).Int64()
		encoded[i] = alphabet[digit]
		value.Rsh(value, 5)
	}
	return string(encoded), nil
}
