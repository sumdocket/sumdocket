package engine

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/money"
)

// The units timeline: every change in units held, by taxpayer, security and
// classification, in processing order. It is built before the main pass so
// that rule 4 can look ahead to a window's end; units never depend on ACB, so
// the lookahead is safe. It also sizes cash-in-lieu fractions (rule 8).

// move is one change in units held.
type move struct {
	pos  int // processing position in state.items
	seq  event.Seq
	date date.Date
	tp   event.TaxpayerID
	sec  event.SecurityID
	cls  event.Classification
	in   bool // units added (false: units removed)
	// acquire marks an acquisition for rule 4: buys and reinvested
	// distributions. Splits and opening positions change units without
	// acquiring anything.
	acquire bool
	// exchanged marks units removed by a corporate action: the taxpayer
	// now holds other property in their place (rule 4's substituted
	// property, which the engine does not model).
	exchanged bool
	qty       money.Quantity
}

type unitKey struct {
	tp  event.TaxpayerID
	sec event.SecurityID
	cls event.Classification
}

// accountKey locates units in an account. An opening position without an
// account has account "".
type accountKey struct {
	tp      event.TaxpayerID
	account event.AccountID
	sec     event.SecurityID
}

// timeline holds running units while the moves are recorded.
type timeline struct {
	units    map[unitKey]money.Quantity
	accounts map[accountKey]money.Quantity
}

func (tl timeline) add(k unitKey, a event.AccountID, q money.Quantity) {
	tl.units[k] = tl.units[k].Add(q)
	ak := accountKey{k.tp, a, k.sec}
	tl.accounts[ak] = tl.accounts[ak].Add(q)
}

func (tl timeline) remove(k unitKey, a event.AccountID, q money.Quantity) error {
	left, err := tl.units[k].Sub(q)
	if err != nil {
		return err
	}
	tl.units[k] = left
	ak := accountKey{k.tp, a, k.sec}
	if inAccount, err := tl.accounts[ak].Sub(q); err == nil {
		tl.accounts[ak] = inAccount
	} else {
		tl.accounts[ak] = money.Quantity{} // sold from pooled units held elsewhere
	}
	return nil
}

// recordMoves builds s.moves and the cash-in-lieu fractions (s.fraction).
// It runs after classifyAll and refuses oversells (decision 0010).
func (s *state) recordMoves() error {
	tl := timeline{units: map[unitKey]money.Quantity{}, accounts: map[accountKey]money.Quantity{}}
	for i, it := range s.items {
		seq := it.entry.Seq
		base := move{pos: i, seq: seq, date: it.date}
		switch e := it.entry.Event.(type) {
		case event.OpeningPool:
			m := base
			m.tp, m.sec, m.cls, m.in, m.qty = e.Taxpayer, e.Security, s.classOf[seq], true, e.Units
			tl.add(unitKey{m.tp, m.sec, m.cls}, e.Account, m.qty) // account "" when not stated
			s.moves = append(s.moves, m)
		case event.Split:
			anyHeld := false
			for k, held := range tl.units {
				if k.sec != e.Security || held.IsZero() {
					continue
				}
				anyHeld = true
				after, err := held.MulQuo(e.New, e.Old)
				if err != nil {
					return err
				}
				m := base
				m.tp, m.sec, m.cls = k.tp, k.sec, k.cls
				if m.in, m.qty, err = unitsChange(held, after); err != nil {
					return err
				}
				tl.units[k] = after
				s.moves = append(s.moves, m)
			}
			if !anyHeld {
				return cite.ErrSplitNoHolding.Newf("seq %d: split of %s on %s, but no taxpayer holds units of it (decision 0026)",
					seq, e.Security, it.date)
			}
			for ak, held := range tl.accounts {
				if ak.sec == e.Security && !held.IsZero() {
					tl.accounts[ak], _ = held.MulQuo(e.New, e.Old) // Old > 0 (event validation)
				}
			}
		case event.Reorganization:
			if err := s.exchangeMoves(tl, base, e.Security, e.Receive); err != nil {
				return err
			}
		case event.SpinOff:
			keys := heldKeys(tl.units, func(k unitKey) bool { return k.sec == e.Security })
			if len(keys) == 0 {
				return cite.ErrSpinOffNoHolding.Newf("seq %d: spin-off from %s on %s, but no taxpayer holds units of it",
					seq, e.Security, it.date)
			}
			for _, k := range keys {
				in := base
				in.tp, in.sec, in.cls, in.in, in.acquire = k.tp, e.Receive.Security, k.cls, true, true
				var err error
				if in.qty, err = tl.units[k].MulQuo(e.Receive.UnitsPerOld, one); err != nil {
					return err
				}
				nk := unitKey{k.tp, in.sec, k.cls}
				tl.units[nk] = tl.units[nk].Add(in.qty)
				s.moves = append(s.moves, in)
			}
			if err := distribute(tl.accounts, e.Security, e.Receive); err != nil {
				return err
			}
		case event.ElectedTransfer:
			out := base
			out.tp, out.sec, out.cls, out.qty, out.exchanged = s.ctx.accountOwner[e.Account], e.Security, s.classOf[seq], e.Units, true
			k := unitKey{out.tp, out.sec, out.cls}
			if err := tl.remove(k, e.Account, e.Units); err != nil {
				return cite.ErrInsufficientUnits.Newf("seq %d: transfers %s units of %s but taxpayer %s holds %s (decision 0010)",
					seq, e.Units, e.Security, out.tp, tl.units[k])
			}
			s.moves = append(s.moves, out)
			for _, r := range e.Receive {
				in := out
				in.sec, in.qty, in.in, in.acquire, in.exchanged = r.Security, r.Units, true, true, false
				tl.add(unitKey{in.tp, in.sec, in.cls}, e.Account, r.Units)
				s.moves = append(s.moves, in)
			}
		case event.FractionalCash:
			m := base
			m.tp, m.sec, m.cls = s.ctx.accountOwner[e.Account], e.Security, s.classOf[seq]
			k := unitKey{m.tp, m.sec, m.cls}
			held := tl.units[k]
			fraction, err := held.Sub(held.Floor())
			if err != nil {
				return err
			}
			m.qty = fraction
			if m.qty.IsZero() {
				return cite.ErrNoFraction.Newf("seq %d: cash in lieu, but taxpayer %s holds a whole number of %s units (%s)",
					seq, m.tp, m.sec, held)
			}
			for ak, inAccount := range tl.accounts {
				if ak.tp == m.tp && ak.sec == m.sec && ak.account != e.Account && !inAccount.IsZero() {
					return cite.ErrMultipleAccounts.Newf("seq %d: taxpayer %s also holds %s outside account %s, so the fraction cannot be identified (decision 0021)",
						seq, m.tp, m.sec, e.Account)
				}
			}
			s.fraction[seq] = m.qty
			if err := tl.remove(k, e.Account, m.qty); err != nil {
				return err
			}
			s.moves = append(s.moves, m)
		default:
			t, ok := tradeOf(it.entry.Event)
			if !ok {
				continue
			}
			_, isSell := it.entry.Event.(event.Sell)
			m := base
			m.tp, m.sec, m.cls, m.qty = s.ctx.accountOwner[t.Account], t.Security, s.classOf[seq], t.Quantity
			m.in, m.acquire = !isSell, !isSell
			k := unitKey{m.tp, m.sec, m.cls}
			if isSell {
				if err := tl.remove(k, t.Account, m.qty); err != nil {
					return cite.ErrInsufficientUnits.Newf("seq %d: sells %s units of %s but taxpayer %s holds %s (decision 0010)",
						seq, m.qty, m.sec, m.tp, tl.units[k])
				}
			} else {
				tl.add(k, t.Account, m.qty)
			}
			s.moves = append(s.moves, m)
		}
	}
	return nil
}

// exchangeMoves replaces every unit of old, in every holding and account,
// with the received securities. Received units keep the classification of
// the units they replace and are acquisitions (decision 0046 point 9).
func (s *state) exchangeMoves(tl timeline, base move, old event.SecurityID, receive []event.Received) error {
	keys := heldKeys(tl.units, func(k unitKey) bool { return k.sec == old })
	if len(keys) == 0 {
		return cite.ErrReorgNoHolding.Newf("seq %d: corporate action on %s on %s, but no taxpayer holds units of it",
			base.seq, old, base.date)
	}
	for _, k := range keys {
		held := tl.units[k]
		out := base
		out.tp, out.sec, out.cls, out.qty, out.exchanged = k.tp, k.sec, k.cls, held, true
		tl.units[k] = money.Quantity{}
		s.moves = append(s.moves, out)
		for _, r := range receive {
			n, err := held.MulQuo(r.UnitsPerOld, one)
			if err != nil {
				return err
			}
			in := base
			in.tp, in.sec, in.cls, in.qty, in.in, in.acquire = k.tp, r.Security, k.cls, n, true, true
			nk := unitKey{k.tp, r.Security, k.cls}
			tl.units[nk] = tl.units[nk].Add(n)
			s.moves = append(s.moves, in)
		}
	}
	return exchangeAccounts(tl.accounts, old, receive)
}

// exchangeAccounts moves account holdings of old to the received
// securities in proportion.
func exchangeAccounts(accounts map[accountKey]money.Quantity, old event.SecurityID, receive []event.Received) error {
	for _, k := range heldKeys(accounts, func(k accountKey) bool { return k.sec == old }) {
		held := accounts[k]
		accounts[k] = money.Quantity{}
		for _, r := range receive {
			n, err := held.MulQuo(r.UnitsPerOld, one)
			if err != nil {
				return err
			}
			nk := accountKey{k.tp, k.account, r.Security}
			accounts[nk] = accounts[nk].Add(n)
		}
	}
	return nil
}

// distribute adds the shares received per unit of sec to every account
// holding sec, which keeps its units.
func distribute(accounts map[accountKey]money.Quantity, sec event.SecurityID, r event.Received) error {
	for _, k := range heldKeys(accounts, func(k accountKey) bool { return k.sec == sec }) {
		n, err := accounts[k].MulQuo(r.UnitsPerOld, one)
		if err != nil {
			return err
		}
		nk := accountKey{k.tp, k.account, r.Security}
		accounts[nk] = accounts[nk].Add(n)
	}
	return nil
}

// heldKeys returns the keys of m with a nonzero quantity that match, in a
// fixed order.
func heldKeys[K comparable](m map[K]money.Quantity, match func(K) bool) []K {
	var keys []K
	for k, q := range m {
		if match(k) && !q.IsZero() {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, b K) int { return cmp.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
	return keys
}

var one, _ = money.ParseQuantity("1")

// unitsChange returns the size of the change from before to after, and
// whether units were added.
func unitsChange(before, after money.Quantity) (added bool, change money.Quantity, err error) {
	if after.Cmp(before) > 0 {
		change, err = after.Sub(before)
		return true, change, err
	}
	change, err = before.Sub(after)
	return false, change, err
}
