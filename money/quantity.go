package money

import (
	"fmt"
	"math/big"
)

// Quantity is an exact, non-negative number of units. Fractional units are
// supported (decision 0015).
type Quantity struct {
	r *big.Rat // nil means zero
}

// ParseQuantity parses a non-negative decimal quantity from input. See
// MaxInputDecimals.
func ParseQuantity(s string) (Quantity, error) {
	r, err := parseNonNegative(s)
	if err != nil {
		return Quantity{}, err
	}
	return Quantity{r}, nil
}

func (q Quantity) rat() *big.Rat { return ratOrZero(q.r) }

// Add returns q + o.
func (q Quantity) Add(o Quantity) Quantity { return Quantity{new(big.Rat).Add(q.rat(), o.rat())} }

// Sub returns q - o, or ErrNegativeQuantity if o > q.
func (q Quantity) Sub(o Quantity) (Quantity, error) {
	r := new(big.Rat).Sub(q.rat(), o.rat())
	if r.Sign() < 0 {
		return Quantity{}, fmt.Errorf("%w: %s - %s", ErrNegativeQuantity, q.Exact(), o.Exact())
	}
	return Quantity{r}, nil
}

// Cmp compares q and o and returns -1, 0 or +1.
func (q Quantity) Cmp(o Quantity) int { return q.rat().Cmp(o.rat()) }

// IsZero reports whether q is zero.
func (q Quantity) IsZero() bool { return q.rat().Sign() == 0 }

// Exact returns the exact value: a plain decimal when it terminates,
// otherwise "numerator/denominator". It never rounds.
func (q Quantity) Exact() string { return exactString(q.r) }

// String implements fmt.Stringer with the exact value.
func (q Quantity) String() string { return q.Exact() }

// MarshalText encodes the exact value (see Exact). It never rounds.
func (q Quantity) MarshalText() ([]byte, error) { return []byte(q.Exact()), nil }

// MulQuo returns q × num / den exactly (for example, units after a split).
// It fails if den is zero.
func (q Quantity) MulQuo(num, den Quantity) (Quantity, error) {
	if den.IsZero() {
		return Quantity{}, fmt.Errorf("%w: MulQuo denominator", ErrDivideByZero)
	}
	r := new(big.Rat).Mul(q.rat(), num.rat())
	return Quantity{r.Quo(r, den.rat())}, nil
}

// Floor returns the whole-unit part of q.
func (q Quantity) Floor() Quantity {
	r := q.rat()
	return Quantity{new(big.Rat).SetInt(new(big.Int).Quo(r.Num(), r.Denom()))}
}

// MinQuantity returns the smallest of its arguments, or zero if there are
// none.
func MinQuantity(qs ...Quantity) Quantity {
	if len(qs) == 0 {
		return Quantity{}
	}
	m := qs[0]
	for _, q := range qs[1:] {
		if q.Cmp(m) < 0 {
			m = q
		}
	}
	return m
}

// QuantityOf returns a non-negative amount as a quantity: an amount of a
// foreign currency held as property, counted like units (05 rule 11).
func QuantityOf(a Amount) (Quantity, error) {
	if a.Sign() < 0 {
		return Quantity{}, fmt.Errorf("%w: %s", ErrNegativeQuantity, a)
	}
	return Quantity{new(big.Rat).Set(a.rat())}, nil
}
