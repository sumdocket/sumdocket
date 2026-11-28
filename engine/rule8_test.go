package engine

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

const (
	consolidate = `{"kind":"split","security":"S1","date":"2025-03-03","new":"1","old":"3"}` + "\n"
	fraction    = `{"kind":"fractional_cash","account":"A1","security":"S1","date":"2025-03-10","proceeds":"5","currency":"CAD"}` + "\n"
)

func TestFractionalCashWithoutFraction(t *testing.T) {
	in := defs + trade("buy", "2025-01-06", "99", "990") + consolidate + fraction // 99 / 3 = 33 exactly
	if _, err := Compute(load(t, in), dt(t, "2025-12-31"), nil); !cite.IsCode(err, cite.ErrNoFraction) {
		t.Errorf("err = %v, want %s", err, cite.ErrNoFraction)
	}
}

// Decision 0021: a pool spread over two accounts cannot say which account's
// fraction was cashed out.
func TestFractionalCashWithTwoAccounts(t *testing.T) {
	in := `{"kind":"define_taxpayer","id":"T1"}
{"kind":"define_account","id":"A1","taxpayer":"T1","type":"taxable"}
{"kind":"define_account","id":"A2","taxpayer":"T1","type":"taxable"}
{"kind":"define_security","id":"S1","issuer":"X","class":"common","currency":"CAD"}
{"kind":"classify","security":"S1","classification":"capital"}
` + tradeIn("A1", "buy", "2025-01-06", "50", "500") + tradeIn("A2", "buy", "2025-01-07", "50", "500") + consolidate + fraction
	if _, err := Compute(load(t, in), dt(t, "2025-12-31"), nil); !cite.IsCode(err, cite.ErrMultipleAccounts) {
		t.Errorf("err = %v, want %s", err, cite.ErrMultipleAccounts)
	}
}

// A fractional disposition at a loss is an ordinary disposition: it needs a
// declaration like any loss sale (decisions 0009, 0021).
func TestFractionalLossNeedsDeclaration(t *testing.T) {
	in := defs + trade("buy", "2025-01-06", "100", "1000") + consolidate +
		`{"kind":"fractional_cash","account":"A1","security":"S1","date":"2025-03-10","proceeds":"1","currency":"CAD"}` + "\n"
	if _, err := Compute(load(t, in), dt(t, "2025-12-31"), nil); !cite.IsCode(err, cite.ErrDeclarationMissing) {
		t.Errorf("err = %v, want %s", err, cite.ErrDeclarationMissing)
	}
}

// Decision 0026: a split of a security nobody holds is refused, like a
// return of capital (decision 0020), instead of vanishing from the ledger.
func TestSplitWithNoHolding(t *testing.T) {
	for name, in := range map[string]string{
		"never held":      defs + consolidate,
		"after full sale": defs + trade("buy", "2025-01-06", "10", "100") + trade("sell", "2025-02-03", "10", "120") + consolidate,
	} {
		if _, err := Compute(load(t, in), dt(t, "2025-12-31"), nil); !cite.IsCode(err, cite.ErrSplitNoHolding) {
			t.Errorf("%s: err = %v, want %s", name, err, cite.ErrSplitNoHolding)
		}
	}
}

// Units held only as business property still count as held: the split
// changes them, so it is not refused (decision 0026). The 1:3 consolidation
// leaves 3 of the 9 units, so selling 3 works and selling 4 is an oversell.
func TestSplitOfBusinessOnlyHolding(t *testing.T) {
	held := unclassified + `{"kind":"classify","security":"S1","classification":"business"}` + "\n" +
		trade("buy", "2025-01-06", "9", "90") + consolidate
	if _, err := Compute(load(t, held+trade("sell", "2025-04-01", "3", "40")), dt(t, "2025-12-31"), nil); err != nil {
		t.Errorf("selling all 3 units after the consolidation: %v", err)
	}
	_, err := Compute(load(t, held+trade("sell", "2025-04-01", "4", "40")), dt(t, "2025-12-31"), nil)
	if !cite.IsCode(err, cite.ErrInsufficientUnits) {
		t.Errorf("selling 4 of 3 units: err = %v, want %s", err, cite.ErrInsufficientUnits)
	}
}
