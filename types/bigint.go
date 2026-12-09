package types

import (
	"fmt"
	"github.com/melaralabs/melara-go/internal/locales"
	"math/big"
)

// MustNewBigIntFromString parses a base 10 integer and panics if it is invalid.
// Avoid it in production code.
func MustNewBigIntFromString(s string) *big.Int {
	i, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic(fmt.Errorf(locales.FailedToParseStringAsBigInt))
	}

	return i
}
