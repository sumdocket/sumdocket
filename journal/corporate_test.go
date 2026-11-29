package journal

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/money"
)

func amount(s string) *money.Amount { v := a(s); return &v }

func reorg(route event.Route, receive ...event.SecurityID) event.Reorganization {
	r := event.Reorganization{Route: route, Security: "S1", Date: d("2025-06-02"), Currency: "CAD", Attest: "circular"}
	for _, s := range receive {
		r.Receive = append(r.Receive, event.Received{Security: s, UnitsPerOld: q("1"), FMVPerUnit: amount("10")})
	}
	return r
}

// Corporate actions refer to defined securities and accounts; elections
// refer to an active event of the right kind, once per taxpayer.
func TestCorporateActionReferences(t *testing.T) {
	j := setup(t)                                                                                               // T1, A1, S1
	mustAppend(t, j, event.DefineSecurity{ID: "S2", Issuer: "Y", Class: "common", Currency: "CAD"})             // 4
	exchange := mustAppend(t, j, reorg(event.Route851, "S2"))                                                   // 5
	mustAppend(t, j, reorg(event.Route86, "S2"))                                                                // 6
	spin := mustAppend(t, j, event.SpinOff{Security: "S1", Date: d("2025-07-01"), Currency: "CAD", Attest: "x", // 7
		Receive:            event.Received{Security: "S2", UnitsPerOld: q("1"), FMVPerUnit: amount("1")},
		OriginalFMVPerUnit: a("9")})
	mustAppend(t, j, event.ElectedTransfer{Account: "A1", Security: "S1", Date: d("2025-08-01"), Units: q("1"), // 8
		Currency: "CAD", FMV: a("1"), ElectedAmount: a("1"), Attest: "x",
		Receive: []event.TransferReceived{{Security: "S2", Units: q("1"), FMV: a("1"), Type: event.ShareCommon}}})
	out := mustAppend(t, j, event.RolloverElectionOut{Taxpayer: "T1", Reorganization: exchange, Attest: "x"})
	mustAppend(t, j, event.SpinOffElection{Taxpayer: "T1", SpinOff: spin, Year: 2026, Attest: "x"})

	bad := map[string]struct {
		e    event.Event
		code cite.ErrorCode
	}{
		"reorg unknown old":       {event.Reorganization{Route: event.Route851, Security: "S9", Date: d("2025-06-02"), Currency: "CAD", Attest: "x", Receive: []event.Received{{Security: "S2", UnitsPerOld: q("1")}}}, cite.ErrUnknownSecurity},
		"reorg unknown received":  {reorg(event.Route851, "S9"), cite.ErrUnknownSecurity},
		"transfer unknown acct":   {event.ElectedTransfer{Account: "A9", Security: "S1", Date: d("2025-08-01"), Units: q("1"), Currency: "CAD", FMV: a("1"), ElectedAmount: a("1"), Attest: "x", Receive: []event.TransferReceived{{Security: "S2", Units: q("1"), FMV: a("1"), Type: event.ShareCommon}}}, cite.ErrBadReference},
		"transfer unknown shares": {event.ElectedTransfer{Account: "A1", Security: "S1", Date: d("2025-08-01"), Units: q("1"), Currency: "CAD", FMV: a("1"), ElectedAmount: a("1"), Attest: "x", Receive: []event.TransferReceived{{Security: "S9", Units: q("1"), FMV: a("1"), Type: event.ShareCommon}}}, cite.ErrUnknownSecurity},
		"spin-off unknown shares": {event.SpinOff{Security: "S1", Date: d("2025-07-01"), Currency: "CAD", Attest: "x", Receive: event.Received{Security: "S9", UnitsPerOld: q("1"), FMVPerUnit: amount("1")}, OriginalFMVPerUnit: a("9")}, cite.ErrUnknownSecurity},
		"election-out twice":      {event.RolloverElectionOut{Taxpayer: "T1", Reorganization: exchange, Attest: "x"}, cite.ErrInvalidEvent},
		"election-out on 86":      {event.RolloverElectionOut{Taxpayer: "T1", Reorganization: 6, Attest: "x"}, cite.ErrBadReference},
		"election-out on a buy":   {event.RolloverElectionOut{Taxpayer: "T1", Reorganization: 3, Attest: "x"}, cite.ErrBadReference},
		"election-out missing":    {event.RolloverElectionOut{Taxpayer: "T1", Reorganization: 99, Attest: "x"}, cite.ErrBadReference},
		"election-out unknown tp": {event.RolloverElectionOut{Taxpayer: "T9", Reorganization: exchange, Attest: "x"}, cite.ErrBadReference},
		"spin election twice":     {event.SpinOffElection{Taxpayer: "T1", SpinOff: spin, Year: 2025, Attest: "x"}, cite.ErrInvalidEvent},
		"spin election on reorg":  {event.SpinOffElection{Taxpayer: "T1", SpinOff: exchange, Year: 2025, Attest: "x"}, cite.ErrBadReference},
		"spin election unknown":   {event.SpinOffElection{Taxpayer: "T9", SpinOff: spin, Year: 2025, Attest: "x"}, cite.ErrBadReference},
	}
	for name, c := range bad {
		_, err := j.Append(c.e)
		wantCode(t, name, err, c.code)
	}

	// An election is filed with the return for the spin-off's year or later.
	j2 := setup(t)
	mustAppend(t, j2, event.DefineSecurity{ID: "S2", Issuer: "Y", Class: "common", Currency: "CAD"})
	s2 := mustAppend(t, j2, event.SpinOff{Security: "S1", Date: d("2025-07-01"), Currency: "CAD", Attest: "x",
		Receive: event.Received{Security: "S2", UnitsPerOld: q("1"), FMVPerUnit: amount("1")}, OriginalFMVPerUnit: a("9")})
	_, err := j2.Append(event.SpinOffElection{Taxpayer: "T1", SpinOff: s2, Year: 2024, Attest: "x"})
	wantCode(t, "election before the spin-off's year", err, cite.ErrInvalidEvent)

	// A referenced corporate action cannot be reversed; reversing the
	// election frees it, and the taxpayer may then elect again.
	_, err = j.Append(event.Reversal{Target: exchange})
	wantCode(t, "reverse referenced reorganization", err, cite.ErrBadReference)
	mustAppend(t, j, event.Reversal{Target: out})
	mustAppend(t, j, event.RolloverElectionOut{Taxpayer: "T1", Reorganization: exchange, Attest: "x"})
}

// A loss on a taxable exchange, or an election-out, needs a declaration
// (decision 0047 point 4); other routes produce no loss.
func TestDeclarationOnReorganization(t *testing.T) {
	j := setup(t)
	mustAppend(t, j, event.DefineSecurity{ID: "S2", Issuer: "Y", Class: "common", Currency: "CAD"})
	tx := reorg(event.RouteTaxable, "S2")
	taxable := mustAppend(t, j, tx)
	exchange := mustAppend(t, j, reorg(event.Route851, "S2"))
	amal := mustAppend(t, j, reorg(event.Route87, "S2"))
	mustAppend(t, j, event.RegisteredRepurchaseDeclaration{Sale: taxable, Quantity: q("0")})
	mustAppend(t, j, event.RegisteredRepurchaseDeclaration{Sale: exchange, Quantity: q("0")})
	_, err := j.Append(event.RegisteredRepurchaseDeclaration{Sale: amal, Quantity: q("0")})
	wantCode(t, "declaration on an amalgamation", err, cite.ErrBadReference)
}
