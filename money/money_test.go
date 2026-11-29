package money

import (
	"errors"
	"testing"
)

func mustAmount(t *testing.T, s string) Amount {
	t.Helper()
	a, err := ParseAmount(s)
	if err != nil {
		t.Fatalf("ParseAmount(%q): %v", s, err)
	}
	return a
}

func mustQty(t *testing.T, s string) Quantity {
	t.Helper()
	q, err := ParseQuantity(s)
	if err != nil {
		t.Fatalf("ParseQuantity(%q): %v", s, err)
	}
	return q
}

func TestParseAmountValid(t *testing.T) {
	cases := map[string]string{
		"0":           "0",
		"1000":        "1000",
		"1000.00":     "1000",
		"10.5":        "10.5",
		"0.00000001":  "0.00000001",
		"12.34560000": "12.3456",
	}
	for in, want := range cases {
		if got := mustAmount(t, in).Exact(); got != want {
			t.Errorf("ParseAmount(%q).Exact() = %q, want %q", in, got, want)
		}
	}
}

func TestParseAmountRejects(t *testing.T) {
	bad := []string{
		"", " ", "-1", "+1", "1e3", ".5", "5.", "1,000", "1 000",
		"0x10", "1/2", "NaN", "Inf", "1.000000001", "01.5x", "--1",
	}
	for _, in := range bad {
		if _, err := ParseAmount(in); err == nil {
			t.Errorf("ParseAmount(%q) succeeded, want error", in)
		} else if !errors.Is(err, ErrInvalidDecimal) {
			t.Errorf("ParseAmount(%q) error %v, want ErrInvalidDecimal", in, err)
		}
	}
}

func TestParseQuantityRejectsNegativeAndOverPrecision(t *testing.T) {
	for _, in := range []string{"-5", "0.123456789"} {
		if _, err := ParseQuantity(in); !errors.Is(err, ErrInvalidDecimal) {
			t.Errorf("ParseQuantity(%q) err = %v, want ErrInvalidDecimal", in, err)
		}
	}
	if q := mustQty(t, "0.12345678"); q.Exact() != "0.12345678" {
		t.Errorf("fractional quantity = %s", q.Exact())
	}
}

// The three arithmetic shapes the rules need, using 05's worked-example numbers.
func TestExampleArithmetic(t *testing.T) {
	// 05 rule 2: $1,000 + $10 commission = ACB $1,010.
	if got := mustAmount(t, "1000").Add(mustAmount(t, "10")); got.Exact() != "1010" {
		t.Errorf("1000+10 = %s", got.Exact())
	}
	// 05 rule 2: $1,300 - $15 - $1,010 = $275 gain.
	gain := mustAmount(t, "1300").Sub(mustAmount(t, "15")).Sub(mustAmount(t, "1010"))
	if gain.Exact() != "275" {
		t.Errorf("gain = %s", gain.Exact())
	}
	// 05 rule 3: pool $2,400 / 200 units, selling 50 allocates $600.
	alloc, err := mustAmount(t, "2400").MulQuo(mustQty(t, "50"), mustQty(t, "200"))
	if err != nil || alloc.Exact() != "600" {
		t.Errorf("2400*50/200 = %s, %v", alloc.Exact(), err)
	}
	// 05 rule 4: $400 loss, 40 of 100 reacquired: $160 denied.
	denied, err := mustAmount(t, "400").MulQuo(mustQty(t, "40"), mustQty(t, "100"))
	if err != nil || denied.Exact() != "160" {
		t.Errorf("400*40/100 = %s, %v", denied.Exact(), err)
	}
}

func TestMul(t *testing.T) {
	// 05 rule 6 shape: a per-unit return of capital times units held.
	if got := mustAmount(t, "0.5").Mul(mustQty(t, "150")); got.Exact() != "75" {
		t.Errorf("0.5 x 150 = %s", got.Exact())
	}
}

func TestLossesAreNegativeAmounts(t *testing.T) {
	loss := mustAmount(t, "600").Sub(mustAmount(t, "1000"))
	if loss.Sign() != -1 || loss.Exact() != "-400" {
		t.Errorf("600-1000 = %s sign %d", loss.Exact(), loss.Sign())
	}
}

func TestNonTerminatingStaysExact(t *testing.T) {
	avg, err := mustAmount(t, "100").MulQuo(mustQty(t, "1"), mustQty(t, "3"))
	if err != nil {
		t.Fatal(err)
	}
	if avg.Exact() != "100/3" {
		t.Errorf("100/3 exact = %q", avg.Exact())
	}
	// Multiplying back is exact: no drift.
	back, err := avg.MulQuo(mustQty(t, "3"), mustQty(t, "1"))
	if err != nil || !back.Equal(mustAmount(t, "100")) {
		t.Errorf("(100/3)*3 = %s, %v", back.Exact(), err)
	}
}

func TestDivisionByZero(t *testing.T) {
	if _, err := mustAmount(t, "1").MulQuo(mustQty(t, "1"), Quantity{}); !errors.Is(err, ErrDivideByZero) {
		t.Errorf("MulQuo(_, 0) err = %v", err)
	}
}

func TestQuantityArithmetic(t *testing.T) {
	a, b := mustQty(t, "150"), mustQty(t, "50")
	if a.Add(b).Exact() != "200" {
		t.Error("150+50")
	}
	d, err := a.Sub(b)
	if err != nil || d.Exact() != "100" {
		t.Errorf("150-50 = %s, %v", d.Exact(), err)
	}
	if _, err := b.Sub(a); !errors.Is(err, ErrNegativeQuantity) {
		t.Errorf("50-150 err = %v", err)
	}
	if a.Cmp(b) != 1 || b.Cmp(a) != -1 || a.Cmp(mustQty(t, "150.0")) != 0 {
		t.Error("Cmp")
	}
	if !(Quantity{}).IsZero() || a.IsZero() {
		t.Error("IsZero")
	}
}

func TestZeroValuesAreUsable(t *testing.T) {
	var a Amount
	var q Quantity
	if a.Exact() != "0" || q.Exact() != "0" || !a.IsZero() || a.Sign() != 0 {
		t.Error("zero values")
	}
	if a.Add(mustAmount(t, "1")).Exact() != "1" {
		t.Error("zero + 1")
	}
}

func TestImmutability(t *testing.T) {
	a := mustAmount(t, "10")
	_ = a.Add(mustAmount(t, "5"))
	if a.Exact() != "10" {
		t.Errorf("a mutated to %s", a.Exact())
	}
	q := mustQty(t, "10")
	_ = q.Add(mustQty(t, "5"))
	if q.Exact() != "10" {
		t.Errorf("q mutated to %s", q.Exact())
	}
}

// Rounding is a display concern (decision 0015): cents, half away from zero.
func TestDisplayRounding(t *testing.T) {
	cases := []struct{ in, want string }{
		{"0.005", "0.01"},
		{"0.004", "0.00"},
		{"1.005", "1.01"},
		{"1010", "1010.00"},
		{"12.3456", "12.35"},
		{"0.00000001", "0.00"},
	}
	for _, c := range cases {
		if got := mustAmount(t, c.in).Cents(); got != c.want {
			t.Errorf("Cents(%s) = %s, want %s", c.in, got, c.want)
		}
	}
	neg := mustAmount(t, "0").Sub(mustAmount(t, "0.005"))
	if got := neg.Cents(); got != "-0.01" {
		t.Errorf("Cents(-0.005) = %s, want -0.01", got)
	}
	tiny := mustAmount(t, "0").Sub(mustAmount(t, "0.001"))
	if got := tiny.Cents(); got != "0.00" {
		t.Errorf("Cents(-0.001) = %s, want 0.00 (no negative zero)", got)
	}
	third, _ := mustAmount(t, "2").MulQuo(mustQty(t, "1"), mustQty(t, "3"))
	if got := third.Cents(); got != "0.67" {
		t.Errorf("Cents(2/3) = %s", got)
	}
}

func TestRoundingDoesNotChangeValue(t *testing.T) {
	a := mustAmount(t, "12.3456")
	_ = a.Cents()
	if a.Exact() != "12.3456" {
		t.Error("Cents mutated value")
	}
}

func TestParseExactRoundTrip(t *testing.T) {
	for _, s := range []string{"0", "1", "1010", "0.5", "123.45678901", "99999999999999999999.99"} {
		a, err := ParseAmount(s)
		if err != nil {
			// 123.45678901 has 8 dp: valid. Anything erroring here is a bug.
			t.Fatalf("ParseAmount(%q): %v", s, err)
		}
		b, err := ParseAmount(a.Exact())
		if err != nil || !a.Equal(b) {
			t.Errorf("round trip %q -> %q failed: %v", s, a.Exact(), err)
		}
	}
}

// Property: (a / q) * q == a exactly, for many a and q.
func TestPropertyDivMulIsExact(t *testing.T) {
	amounts := []string{"0", "1", "0.01", "1000", "1234.56789", "7", "99999.99999999"}
	qtys := []string{"1", "3", "7", "0.5", "0.33333333", "200", "12345.6789"}
	for _, as := range amounts {
		for _, qs := range qtys {
			a, q := mustAmount(t, as), mustQty(t, qs)
			per, err := a.MulQuo(mustQty(t, "1"), q)
			if err != nil {
				t.Fatal(err)
			}
			back, err := per.MulQuo(q, mustQty(t, "1"))
			if err != nil || !back.Equal(a) {
				t.Errorf("(%s/%s)*%s = %s", as, qs, qs, back.Exact())
			}
		}
	}
}

func FuzzParseAmount(f *testing.F) {
	for _, s := range []string{"0", "1000.00", "0.00000001", "-1", "1e3", ".5", "", "1.000000001"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		a, err := ParseAmount(s)
		if err != nil {
			return
		}
		if a.Sign() < 0 {
			t.Fatalf("ParseAmount(%q) produced negative %s", s, a.Exact())
		}
		b, err := ParseAmount(a.Exact())
		if err != nil || !a.Equal(b) {
			t.Fatalf("round trip of %q via %q failed: %v", s, a.Exact(), err)
		}
	})
}

func TestMarshalTextIsExact(t *testing.T) {
	third, _ := mustAmount(t, "1").MulQuo(mustQty(t, "1"), mustQty(t, "3"))
	for v, want := range map[interface{ MarshalText() ([]byte, error) }]string{
		mustAmount(t, "1010.50"): "1010.5",
		third:                    "1/3",
		mustQty(t, "0.5"):        "0.5",
	} {
		b, err := v.MarshalText()
		if err != nil || string(b) != want {
			t.Errorf("MarshalText = %q, %v; want %q", b, err, want)
		}
	}
}

func TestQuantityMulQuoAndFloor(t *testing.T) {
	// 05 rule 8: a 1:3 consolidation of 100 units leaves 33 1/3.
	after, err := mustQty(t, "100").MulQuo(mustQty(t, "1"), mustQty(t, "3"))
	if err != nil || after.Exact() != "100/3" {
		t.Fatalf("100 x 1/3 = %s, %v", after.Exact(), err)
	}
	if after.Floor().Exact() != "33" {
		t.Errorf("floor(100/3) = %s", after.Floor().Exact())
	}
	if _, err := after.MulQuo(mustQty(t, "1"), Quantity{}); !errors.Is(err, ErrDivideByZero) {
		t.Errorf("MulQuo by zero: %v", err)
	}
}

func TestMinQuantity(t *testing.T) {
	// The superficial-loss formula (decision 0003): min(sold, acquired, held at end).
	if got := MinQuantity(mustQty(t, "100"), mustQty(t, "40"), mustQty(t, "40")); got.Exact() != "40" {
		t.Errorf("min(100, 40, 40) = %s", got.Exact())
	}
	if !MinQuantity().IsZero() {
		t.Error("MinQuantity() should be zero")
	}
}

func TestParseSignedAmount(t *testing.T) {
	for in, want := range map[string]string{"-0.25": "-0.25", "12.5": "12.5", "0": "0"} {
		a, err := ParseSignedAmount(in)
		if err != nil || a.Exact() != want {
			t.Errorf("ParseSignedAmount(%q) = %s, %v; want %s", in, a.Exact(), err, want)
		}
	}
	for _, in := range []string{"--1", "-", "+1", "-1e3", "-0.123456789"} {
		if _, err := ParseSignedAmount(in); !errors.Is(err, ErrInvalidDecimal) {
			t.Errorf("ParseSignedAmount(%q) err = %v", in, err)
		}
	}
}

func TestQuantityOf(t *testing.T) {
	a, err := ParseAmount("1010.5")
	if err != nil {
		t.Fatal(err)
	}
	q, err := QuantityOf(a)
	if err != nil || q.Exact() != "1010.5" {
		t.Errorf("QuantityOf(1010.5) = %s, %v", q, err)
	}
	if _, err := QuantityOf(Amount{}.Sub(a)); !errors.Is(err, ErrNegativeQuantity) {
		t.Errorf("QuantityOf(-1010.5): err = %v, want ErrNegativeQuantity", err)
	}
}

func TestAbs(t *testing.T) {
	for in, want := range map[string]string{"-12.5": "12.5", "3": "3", "0": "0"} {
		a, err := ParseSignedAmount(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := a.Abs().Exact(); got != want {
			t.Errorf("Abs(%s) = %s, want %s", in, got, want)
		}
	}
}
