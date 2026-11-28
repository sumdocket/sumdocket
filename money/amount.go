package money

import (
	"fmt"
	"math/big"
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

func (a Amount) rat() *big.Rat { return ratOrZero(a.r) }

// Add returns a + b.
func (a Amount) Add(b Amount) Amount { return Amount{new(big.Rat).Add(a.rat(), b.rat())} }

// Sub returns a - b.
func (a Amount) Sub(b Amount) Amount { return Amount{new(big.Rat).Sub(a.rat(), b.rat())} }

// Neg returns -a.
func (a Amount) Neg() Amount { return Amount{new(big.Rat).Neg(a.rat())} }

// Abs returns |a|.
func (a Amount) Abs() Amount { return Amount{new(big.Rat).Abs(a.rat())} }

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

// DivQuantity returns a / q exactly (for example, average cost per unit).
// It fails if q is zero.
func (a Amount) DivQuantity(q Quantity) (Amount, error) {
	if q.IsZero() {
		return Amount{}, fmt.Errorf("%w: DivQuantity", ErrDivideByZero)
	}
	return Amount{new(big.Rat).Quo(a.rat(), q.rat())}, nil
}

// Cmp compares a and b and returns -1, 0 or +1.
func (a Amount) Cmp(b Amount) int { return a.rat().Cmp(b.rat()) }

// Equal reports whether a and b are exactly equal.
func (a Amount) Equal(b Amount) bool { return a.Cmp(b) == 0 }

// Sign returns -1, 0 or +1.
func (a Amount) Sign() int { return a.rat().Sign() }

// IsZero reports whether a is zero.
func (a Amount) IsZero() bool { return a.Sign() == 0 }

// Exact returns the exact value: a plain decimal when it terminates,
// otherwise "numerator/denominator". It never rounds.
func (a Amount) Exact() string { return exactString(a.r) }

// String implements fmt.Stringer with the exact value. Display code must use
// Format with an explicit RoundingPolicy instead.
func (a Amount) String() string { return a.Exact() }

// Format renders a for display under policy p. This is the only place an
// Amount is ever rounded, and it never changes the value of a.
func (a Amount) Format(p RoundingPolicy) string { return p.format(a.rat()) }

// MarshalText encodes the exact value (see Exact). It never rounds.
func (a Amount) MarshalText() ([]byte, error) { return []byte(a.Exact()), nil }
