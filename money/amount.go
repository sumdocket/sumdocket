package money

import (
	"fmt"
	"math/big"
	"strings"
)

// Amount is an exact CAD amount. It may be negative (a capital loss is a
// negative gain); amounts parsed from input are never negative.
type Amount struct {
	r *big.Rat // nil means zero
}

// ParseAmount parses a non-negative decimal amount from input, such as an
// event's cost, proceeds or commission. See MaxInputDecimals.
func ParseAmount(s string) (Amount, error) {
	r, err := parseNonNegative(s)
	if err != nil {
		return Amount{}, err
	}
	return Amount{r}, nil
}

// ParseSignedAmount is ParseAmount allowing a leading minus sign, for the few
// inputs that can be negative (a negative T3 box 42 return of capital).
func ParseSignedAmount(s string) (Amount, error) {
	if rest, neg := strings.CutPrefix(s, "-"); neg {
		a, err := ParseAmount(rest)
		return Amount{}.Sub(a), err
	}
	return ParseAmount(s)
}

func (a Amount) rat() *big.Rat { return ratOrZero(a.r) }

// Add returns a + b.
func (a Amount) Add(b Amount) Amount { return Amount{new(big.Rat).Add(a.rat(), b.rat())} }

// Sub returns a - b.
func (a Amount) Sub(b Amount) Amount { return Amount{new(big.Rat).Sub(a.rat(), b.rat())} }

// Mul returns a × q exactly (for example, a per-unit amount times units).
func (a Amount) Mul(q Quantity) Amount { return Amount{new(big.Rat).Mul(a.rat(), q.rat())} }

// MulQuo returns a × num / den exactly. It is the shape of every
// proportional allocation the rules need (pool ACB allocated to units sold,
// a loss prorated over units reacquired). It fails if den is zero.
func (a Amount) MulQuo(num, den Quantity) (Amount, error) {
	if den.IsZero() {
		return Amount{}, fmt.Errorf("%w: MulQuo denominator", ErrDivideByZero)
	}
	r := new(big.Rat).Mul(a.rat(), num.rat())
	r.Quo(r, den.rat())
	return Amount{r}, nil
}

// Cmp compares a and b and returns -1, 0 or +1.
func (a Amount) Cmp(b Amount) int { return a.rat().Cmp(b.rat()) }

// Equal reports whether a and b are exactly equal.
func (a Amount) Equal(b Amount) bool { return a.Cmp(b) == 0 }

// Abs returns the magnitude of a.
func (a Amount) Abs() Amount {
	if a.Sign() < 0 {
		return Amount{}.Sub(a)
	}
	return a
}

// Sign returns -1, 0 or +1.
func (a Amount) Sign() int { return a.rat().Sign() }

// IsZero reports whether a is zero.
func (a Amount) IsZero() bool { return a.Sign() == 0 }

// Exact returns the exact value: a plain decimal when it terminates,
// otherwise "numerator/denominator". It never rounds.
func (a Amount) Exact() string { return exactString(a.r) }

// String implements fmt.Stringer with the exact value. Display code uses
// Cents instead.
func (a Amount) String() string { return a.Exact() }

// Cents formats a for display with two decimals, rounding half away from
// zero: 0.005 shows as "0.01" and -0.005 as "-0.01". A value that rounds to
// zero shows as "0.00", never "-0.00". This is the engine's only rounding
// (decision 0015); it never changes the value of a.
func (a Amount) Cents() string {
	// n = |a| in cents, rounded half up: floor(|a| * 100 + 1/2).
	x := new(big.Rat).Abs(a.rat())
	x.Mul(x, big.NewRat(100, 1))
	x.Add(x, big.NewRat(1, 2))
	n := new(big.Int).Quo(x.Num(), x.Denom())

	digits := n.String()
	for len(digits) < 3 { // at least one whole digit and two decimals
		digits = "0" + digits
	}
	s := digits[:len(digits)-2] + "." + digits[len(digits)-2:]
	if a.Sign() < 0 && n.Sign() != 0 {
		return "-" + s
	}
	return s
}

// MarshalText encodes the exact value (see Exact). It never rounds.
func (a Amount) MarshalText() ([]byte, error) { return []byte(a.Exact()), nil }
