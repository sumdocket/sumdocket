package event

import (
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/money"
)

func ptr(a money.Amount) *money.Amount { return &a }

func validReorg(t *testing.T) Reorganization {
	return Reorganization{
		Route: Route86, Security: "S1", Date: d(t, "2025-06-02"), Currency: "CAD",
		Receive: []Received{
			{Security: "S2", UnitsPerOld: qty(t, "1"), FMVPerUnit: ptr(amt(t, "40"))},
			{Security: "S3", UnitsPerOld: qty(t, "0.5"), FMVPerUnit: ptr(amt(t, "20"))},
		},
		BootPerOld: ptr(amt(t, "2")),
		Attest:     "Information circular of 2025-04-15, section 4.2",
	}
}

func validTransfer(t *testing.T) ElectedTransfer {
	return ElectedTransfer{
		Account: "A1", Security: "S1", Date: d(t, "2025-06-02"), Units: qty(t, "100"), Currency: "CAD",
		FMV: amt(t, "1600"), ElectedAmount: amt(t, "1000"),
		Receive: []TransferReceived{{Security: "S9", Units: qty(t, "100"), FMV: amt(t, "1600"), Type: ShareCommon}},
		Attest:  "T2057 filed jointly 2025-09-30",
	}
}

func validSpinOff(t *testing.T) SpinOff {
	return SpinOff{
		Security: "S1", Date: d(t, "2025-07-01"), Currency: "USD",
		Receive:            Received{Security: "S4", UnitsPerOld: qty(t, "0.25"), FMVPerUnit: ptr(amt(t, "30"))},
		OriginalFMVPerUnit: amt(t, "120"),
		Attest:             "Form 8937 and the 86.1 information filing",
	}
}

func TestCorporateActionsValid(t *testing.T) {
	oneClass := validReorg(t)
	oneClass.Route, oneClass.BootPerOld = Route851, nil
	oneClass.Receive = []Received{{Security: "S2", UnitsPerOld: qty(t, "1.5")}}

	percent := validReorg(t)
	percent.Route, percent.BootPerOld = Route87, nil
	percent.Receive = []Received{
		{Security: "S2", UnitsPerOld: qty(t, "1"), Percent: ptr(amt(t, "62.5"))},
		{Security: "S3", UnitsPerOld: qty(t, "1"), Percent: ptr(amt(t, "37.5"))},
	}

	taxable := validReorg(t)
	taxable.Route = RouteTaxable

	boot86 := validReorg(t)
	boot86.Receive = boot86.Receive[:1]
	boot86.Receive[0].FMVPerUnit = nil // one class: FMV optional even with boot

	withBoot := validTransfer(t)
	withBoot.Boot = ptr(amt(t, "300"))
	withBoot.Receive = append(withBoot.Receive, TransferReceived{Security: "S8", Units: qty(t, "10"), FMV: amt(t, "100"), Type: SharePreferred})

	for _, e := range []Event{
		validReorg(t), oneClass, percent, taxable, boot86,
		validTransfer(t), withBoot, validSpinOff(t),
		SpinOffElection{Taxpayer: "T1", SpinOff: 7, Year: 2025, Attest: "86.1 election filed with the 2025 return"},
		RolloverElectionOut{Taxpayer: "T1", Reorganization: 7, Attest: "gain included in the 2025 return"},
	} {
		if err := Check(e); err != nil {
			t.Errorf("%s: %v", e.Kind(), err)
		}
	}
}

func TestCorporateActionsInvalid(t *testing.T) {
	r := func(f func(*Reorganization)) Reorganization { e := validReorg(t); f(&e); return e }
	x := func(f func(*ElectedTransfer)) ElectedTransfer { e := validTransfer(t); f(&e); return e }
	s := func(f func(*SpinOff)) SpinOff { e := validSpinOff(t); f(&e); return e }
	invalid := map[string]Event{
		"reorg unknown route":   r(func(e *Reorganization) { e.Route = "85" }),
		"reorg no attest":       r(func(e *Reorganization) { e.Attest = "" }),
		"reorg blank attest":    r(func(e *Reorganization) { e.Attest = "  " }),
		"reorg no receive":      r(func(e *Reorganization) { e.Receive = nil }),
		"reorg receives itself": r(func(e *Reorganization) { e.Receive[1].Security = "S1" }),
		"reorg duplicate class": r(func(e *Reorganization) { e.Receive[1].Security = "S2" }),
		"reorg zero units":      r(func(e *Reorganization) { e.Receive[0].UnitsPerOld = money.Quantity{} }),
		"reorg missing FMV":     r(func(e *Reorganization) { e.Receive[1].FMVPerUnit = nil }),
		"reorg FMV and percent": r(func(e *Reorganization) { e.Receive[0].Percent = ptr(amt(t, "50")) }),
		"reorg zero FMV":        r(func(e *Reorganization) { e.Receive[0].FMVPerUnit = ptr(money.Amount{}) }),
		"reorg zero boot":       r(func(e *Reorganization) { e.BootPerOld = ptr(money.Amount{}) }),
		"reorg boot on 51":      r(func(e *Reorganization) { e.Route = Route51 }),
		"reorg boot on 85.1":    r(func(e *Reorganization) { e.Route = Route851 }),
		"reorg boot on 85.1(5)": r(func(e *Reorganization) { e.Route = Route8515 }),
		"reorg boot on 87":      r(func(e *Reorganization) { e.Route = Route87 }),
		"reorg bad currency":    r(func(e *Reorganization) { e.Currency = "usd" }),
		"reorg no date":         r(func(e *Reorganization) { e.Date = date.Date{} }),
		"taxable needs every FMV": r(func(e *Reorganization) {
			e.Route = RouteTaxable
			e.Receive = e.Receive[:1]
			e.Receive[0].FMVPerUnit = nil
		}),
		"taxable with percents": r(func(e *Reorganization) {
			e.Route = RouteTaxable
			e.Receive[0].FMVPerUnit, e.Receive[0].Percent = nil, ptr(amt(t, "50"))
			e.Receive[1].FMVPerUnit, e.Receive[1].Percent = nil, ptr(amt(t, "50"))
		}),
		"percents not 100": r(func(e *Reorganization) {
			e.Receive[0].FMVPerUnit, e.Receive[0].Percent = nil, ptr(amt(t, "50"))
			e.Receive[1].FMVPerUnit, e.Receive[1].Percent = nil, ptr(amt(t, "49.99999999"))
		}),
		"percent and FMV mixed": r(func(e *Reorganization) { e.Receive[0].FMVPerUnit, e.Receive[0].Percent = nil, ptr(amt(t, "100")) }),
		"percent zero": r(func(e *Reorganization) {
			e.Receive[0].FMVPerUnit, e.Receive[0].Percent = nil, ptr(amt(t, "100"))
			e.Receive[1].FMVPerUnit, e.Receive[1].Percent = nil, ptr(money.Amount{})
		}),

		"transfer no attest":     x(func(e *ElectedTransfer) { e.Attest = "" }),
		"transfer zero units":    x(func(e *ElectedTransfer) { e.Units = money.Quantity{} }),
		"transfer no shares":     x(func(e *ElectedTransfer) { e.Receive = nil }),
		"transfer bad type":      x(func(e *ElectedTransfer) { e.Receive[0].Type = "ordinary" }),
		"transfer no type":       x(func(e *ElectedTransfer) { e.Receive[0].Type = "" }),
		"transfer zero received": x(func(e *ElectedTransfer) { e.Receive[0].Units = money.Quantity{} }),
		"transfer to itself":     x(func(e *ElectedTransfer) { e.Receive[0].Security = "S1" }),
		"transfer zero boot":     x(func(e *ElectedTransfer) { e.Boot = ptr(money.Amount{}) }),
		"transfer no account":    x(func(e *ElectedTransfer) { e.Account = "" }),
		"transfer in USD":        x(func(e *ElectedTransfer) { e.Currency = "USD" }),

		"spin-off no FMV":          s(func(e *SpinOff) { e.Receive.FMVPerUnit = nil }),
		"spin-off percent":         s(func(e *SpinOff) { e.Receive.Percent = ptr(amt(t, "10")) }),
		"spin-off zero FMV":        s(func(e *SpinOff) { e.Receive.FMVPerUnit = ptr(money.Amount{}) }),
		"spin-off zero original":   s(func(e *SpinOff) { e.OriginalFMVPerUnit = money.Amount{} }),
		"spin-off to itself":       s(func(e *SpinOff) { e.Receive.Security = "S1" }),
		"spin-off no attest":       s(func(e *SpinOff) { e.Attest = "" }),
		"spin-off zero units":      s(func(e *SpinOff) { e.Receive.UnitsPerOld = money.Quantity{} }),
		"spin-off election no seq": SpinOffElection{Taxpayer: "T1", Year: 2025},
		"spin-off election year":   SpinOffElection{Taxpayer: "T1", SpinOff: 3},
		"spin-off election no tp":  SpinOffElection{SpinOff: 3, Year: 2025},
		"election-out no seq":      RolloverElectionOut{Taxpayer: "T1"},
		"election-out no tp":       RolloverElectionOut{Reorganization: 3},
		"spin-off election attest": SpinOffElection{Taxpayer: "T1", SpinOff: 3, Year: 2025},
		"election-out attest":      RolloverElectionOut{Taxpayer: "T1", Reorganization: 3, Attest: " "},
	}
	for name, e := range invalid {
		wantCode(t, name, e.Validate(), cite.ErrInvalidEvent)
	}
}

func TestDeferredRolloverKindsPointToReorganization(t *testing.T) {
	err := CheckKind("rollover_86")
	wantCode(t, "rollover_86", err, cite.ErrUnsupportedEvent)
	if err == nil || !strings.Contains(err.Error(), "reorganization") {
		t.Errorf("rollover_86 refusal does not point to reorganization: %v", err)
	}
}
