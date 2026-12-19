package journal

import (
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/event"
)

func TestMissingFactAttestationsRequireExactActiveBlankDefinition(t *testing.T) {
	j := New()
	no := false
	appendOK := func(e event.Event) event.Seq {
		t.Helper()
		seq, err := j.Append(e)
		if err != nil {
			t.Fatal(err)
		}
		return seq
	}
	reject := func(e event.Event) {
		t.Helper()
		old := j.Head()
		if _, err := j.Append(e); err == nil || j.Head() != old {
			t.Fatalf("accepted invalid input or advanced head: %+v (%v)", e, err)
		}
	}
	appendOK(event.DefineTaxpayer{ID: "T"})
	loc := appendOK(event.DefineAccount{ID: "A", Taxpayer: "T", Type: event.AccountTaxable})
	setLoc := appendOK(event.DefineAccount{ID: "B", Taxpayer: "T", Type: event.AccountTaxable, Location: event.InCanada})
	sec := appendOK(event.DefineSecurity{ID: "S", Issuer: "Issuer", Class: "Common", Currency: "CAD"})
	setSec := appendOK(event.DefineSecurity{ID: "S2", Issuer: "Issuer", Class: "Common", Currency: "CAD", SpecifiedForeignProperty: &no})
	valid := event.AttestAccountLocation{Account: "A", Definition: loc, Location: event.OutsideCanada, WholeHistory: true}
	invalid := valid
	invalid.Definition = setLoc
	reject(invalid)
	invalid = valid
	invalid.Account = "B"
	invalid.Definition = setLoc
	reject(invalid)
	invalid = valid
	invalid.WholeHistory = false
	reject(invalid)
	invalid = valid
	invalid.Location = ""
	reject(invalid)
	invalid = valid
	invalid.Source = event.Source{File: "broker.csv", SHA256: strings.Repeat("0", 64), Row: 2}
	reject(invalid)
	a := appendOK(valid)
	reject(valid)
	reject(event.Reversal{Target: loc})
	appendOK(event.Reversal{Target: a})
	appendOK(event.Reversal{Target: loc})
	replacement := appendOK(event.DefineAccount{ID: "A", Taxpayer: "T", Type: event.AccountTaxable})
	reject(valid)
	valid.Definition = replacement
	appendOK(valid)
	security := event.AttestSecuritySFP{Security: "S", Definition: sec, SpecifiedForeignProperty: event.SFPNo, WholeHistory: true}
	bad := security
	bad.SpecifiedForeignProperty = ""
	reject(bad)
	bad = security
	bad.Security = "S2"
	bad.Definition = setSec
	reject(bad)
	appendOK(security)
	reject(security)
}

func TestHistoricalAttestationDoesNotAliasCallerOrReader(t *testing.T) {
	j := New()
	_, _ = j.Append(event.DefineTaxpayer{ID: "T"})
	target, err := j.Append(event.DefineSecurity{ID: "S", Issuer: "Issuer", Class: "Common", Currency: "CAD"})
	if err != nil {
		t.Fatal(err)
	}
	answer := event.AttestSecuritySFP{Security: "S", Definition: target, SpecifiedForeignProperty: event.SFPNo, WholeHistory: true}
	seq, err := j.Append(answer)
	if err != nil {
		t.Fatal(err)
	}
	head := j.Head()
	answer.SpecifiedForeignProperty = event.SFPYes
	entry, _ := j.Get(seq)
	got := entry.Event.(event.AttestSecuritySFP)
	got.WholeHistory = false
	active := j.Active()
	active[len(active)-1].Event = got
	stored, _ := j.Get(seq)
	verified := stored.Event.(event.AttestSecuritySFP)
	if verified.SpecifiedForeignProperty != event.SFPNo || !verified.WholeHistory || j.Head() != head {
		t.Fatal("mutation altered stored attestation")
	}
	if err = Verify(j.Entries()); err != nil {
		t.Fatal(err)
	}
}
