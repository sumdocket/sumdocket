// Package money provides exact CAD amounts and unit quantities.
//
// Values are exact rationals (math/big.Rat). There is no floating point in
// the calculation path and no implicit rounding: rounding happens only when a
// value is formatted for display through an explicit RoundingPolicy
// (decision 0015, docs/decisions/0015-exact-arithmetic-and-rounding.md).
//
// Amount and Quantity are immutable value types; every operation returns a
// new value. Their zero values are valid and equal to zero.
package money

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
)

// MaxInputDecimals is the maximum number of fractional digits accepted when
// parsing a decimal amount or quantity from input (decision 0015). Input with
// more digits is rejected, never truncated.
const MaxInputDecimals = 8

var (
	// ErrInvalidDecimal reports malformed or out-of-policy decimal input.
	ErrInvalidDecimal = errors.New("money: invalid decimal")
	// ErrDivideByZero reports a division by a zero quantity.
	ErrDivideByZero = errors.New("money: division by zero")
	// ErrNegativeQuantity reports a quantity operation that would go below zero.
	ErrNegativeQuantity = errors.New("money: negative quantity")
)

// decimalInput is a non-negative plain decimal: no sign, no exponent, no
// separators, no leading zeros (other than a single "0"), and 1 to
// MaxInputDecimals fractional digits when a point is present.
var decimalInput = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]{1,8})?$`)

func parseNonNegative(s string) (*big.Rat, error) {
	if !decimalInput.MatchString(s) {
		return nil, fmt.Errorf("%w: %q (want a non-negative decimal with at most %d decimal places)",
			ErrInvalidDecimal, s, MaxInputDecimals)
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrInvalidDecimal, s)
	}
	return r, nil
}

// ratOrZero returns r, or a new zero Rat when r is nil (the zero value).
func ratOrZero(r *big.Rat) *big.Rat {
	if r == nil {
		return new(big.Rat)
	}
	return r
}

// exactString renders r exactly: a plain decimal (no trailing zeros) when the
// value terminates in base 10, otherwise "numerator/denominator" in lowest
// terms.
func exactString(r *big.Rat) string {
	r = ratOrZero(r)
	d := new(big.Int).Set(r.Denom())
	two, five, zero := big.NewInt(2), big.NewInt(5), new(big.Int)
	m := new(big.Int)
	var twos, fives int
	for m.Mod(d, two).Cmp(zero) == 0 {
		d.Quo(d, two)
		twos++
	}
	for m.Mod(d, five).Cmp(zero) == 0 {
		d.Quo(d, five)
		fives++
	}
	if d.Cmp(big.NewInt(1)) != 0 {
		return r.Num().String() + "/" + r.Denom().String()
	}
	places := max(twos, fives)
	s := r.FloatString(places)
	if places > 0 {
		i := len(s)
		for i > 0 && s[i-1] == '0' {
			i--
		}
		if i > 0 && s[i-1] == '.' {
			i--
		}
		s = s[:i]
	}
	return s
}
