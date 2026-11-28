package money

import (
	"math/big"
	"strings"
)

// RoundingPolicy describes how a value is rounded for display. Rounding
// policy is an engine choice, not tax law (05 Part 7 D; decision 0015).
// It is applied only by Format and never to intermediate results.
type RoundingPolicy struct {
	// Places is the number of fractional digits shown (>= 0).
	Places int
	// Mode is the tie-breaking rule. Only HalfAwayFromZero exists today.
	Mode RoundingMode
}

// RoundingMode selects the tie-breaking rule for display rounding.
type RoundingMode int

const (
	// HalfAwayFromZero rounds .5 away from zero ("half-up" on magnitude):
	// 0.005 -> 0.01 and -0.005 -> -0.01.
	HalfAwayFromZero RoundingMode = iota
)

// DisplayCents is the default display policy: two decimals, half away from
// zero (decision 0015).
var DisplayCents = RoundingPolicy{Places: 2, Mode: HalfAwayFromZero}

// format renders r rounded under p. A value that rounds to zero is shown
// without a minus sign.
func (p RoundingPolicy) format(r *big.Rat) string {
	places := max(p.Places, 0)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)

	// n = floor(|r| * 10^places + 1/2)
	x := new(big.Rat).Abs(r)
	x.Mul(x, new(big.Rat).SetInt(scale))
	x.Add(x, big.NewRat(1, 2))
	n := new(big.Int).Quo(x.Num(), x.Denom())

	digits := n.String()
	if places > 0 {
		if len(digits) <= places {
			digits = strings.Repeat("0", places-len(digits)+1) + digits
		}
		digits = digits[:len(digits)-places] + "." + digits[len(digits)-places:]
	}
	if r.Sign() < 0 && n.Sign() != 0 {
		return "-" + digits
	}
	return digits
}
