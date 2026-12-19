// Package journal is the append-only, in-memory event journal.
//
// The journal assigns sequence numbers, chains a SHA-256 hash over each
// entry's canonical event-file encoding (package eventfile), and enforces structural integrity at append
// time: definitions must precede the events that refer to them
// (decision 0007), references must resolve, and corrections are Reversal
// events, never edits (decision 0014). There is no API to change or remove
// a stored entry.
//
// Tax semantics (pools, classification, superficial loss) are not checked
// here; they belong to the engine.
package journal

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
)

// Hash is a SHA-256 digest.
type Hash [sha256.Size]byte

// Entry is one journal entry.
type Entry struct {
	Seq      event.Seq
	Event    event.Event
	PrevHash Hash
	Hash     Hash
}

// ErrTampered reports a journal whose hash chain does not verify.
var ErrTampered = errors.New("journal: hash chain does not verify")

// Journal is an append-only event journal. The zero value is not usable;
// call New.
type Journal struct {
	entries  []Entry
	attested map[event.Seq]bool // active missing-fact attestation keyed by target definition

	reversed map[event.Seq]bool
	refCount map[event.Seq]int         // active events referring to a seq
	refsOf   map[event.Seq][]event.Seq // what each active event refers to

	taxpayers  map[event.TaxpayerID]event.Seq
	accounts   map[event.AccountID]event.Seq
	securities map[event.SecurityID]event.Seq
	spouse     map[event.TaxpayerID]event.TaxpayerID
	declared   map[event.Seq]event.Seq // sale seq -> declaration seq
	elections  map[election]event.Seq  // one election per taxpayer per event
}

// election identifies a taxpayer's election on a corporate action.
type election struct {
	kind   event.Kind
	target event.Seq
	tp     event.TaxpayerID
}

// New returns an empty journal.
func New() *Journal {
	return &Journal{
		reversed:   map[event.Seq]bool{},
		attested:   map[event.Seq]bool{},
		refCount:   map[event.Seq]int{},
		refsOf:     map[event.Seq][]event.Seq{},
		taxpayers:  map[event.TaxpayerID]event.Seq{},
		accounts:   map[event.AccountID]event.Seq{},
		securities: map[event.SecurityID]event.Seq{},
		spouse:     map[event.TaxpayerID]event.TaxpayerID{},
		declared:   map[event.Seq]event.Seq{},
		elections:  map[election]event.Seq{},
	}
}

// Append validates e, checks its references, and appends it. On error the
// journal is unchanged.
func (j *Journal) Append(e event.Event) (event.Seq, error) {
	if e == nil {
		return 0, cite.ErrInvalidEvent.New("nil event")
	}
	if err := event.CheckKind(string(e.Kind())); err != nil {
		return 0, err
	}
	if err := event.Check(e); err != nil {
		return 0, err
	}
	refs, err := j.check(e)
	if err != nil {
		return 0, err
	}
	seq := event.Seq(len(j.entries) + 1)
	enc, err := eventfile.Encode(e)
	if err != nil {
		return 0, fmt.Errorf("journal: encoding seq %d: %w", seq, err)
	}
	prev := j.Head()
	j.entries = append(j.entries, Entry{Seq: seq, Event: e, PrevHash: prev, Hash: chain(prev, seq, enc)})
	j.apply(seq, e, refs)
	return seq, nil
}

// check verifies e's references against the current state and returns the
// sequence numbers e refers to.
func (j *Journal) check(e event.Event) ([]event.Seq, error) {
	switch e := e.(type) {
	case event.AttestAccountLocation:
		seq, ok := j.accounts[e.Account]
		if !ok || seq != e.Definition {
			return nil, cite.ErrBadReference.New("attestation requires the exact active account definition")
		}
		if j.attested[seq] || j.entries[seq-1].Event.(event.DefineAccount).Location != "" {
			return nil, cite.ErrInvalidEvent.New("account location is already stated")
		}
		return []event.Seq{seq}, nil
	case event.AttestSecuritySFP:
		seq, ok := j.securities[e.Security]
		if !ok || seq != e.Definition {
			return nil, cite.ErrBadReference.New("attestation requires the exact active security definition")
		}
		if j.attested[seq] || j.entries[seq-1].Event.(event.DefineSecurity).SpecifiedForeignProperty != nil {
			return nil, cite.ErrInvalidEvent.New("specified foreign property is already stated")
		}
		return []event.Seq{seq}, nil
	case event.DefineTaxpayer:
		if _, dup := j.taxpayers[e.ID]; dup {
			return nil, cite.ErrInvalidEvent.Newf("taxpayer %s is already defined", e.ID)
		}
		if e.SpouseOf == "" {
			return nil, nil
		}
		s, ok := j.taxpayers[e.SpouseOf]
		if !ok {
			return nil, cite.ErrBadReference.Newf("spouse_of %s: taxpayer not defined earlier in the journal", e.SpouseOf)
		}
		if other, has := j.spouse[e.SpouseOf]; has {
			return nil, cite.ErrInvalidEvent.Newf("taxpayer %s already has a declared spouse (%s)", e.SpouseOf, other)
		}
		return []event.Seq{s}, nil
	case event.DefineAccount:
		if _, dup := j.accounts[e.ID]; dup {
			return nil, cite.ErrInvalidEvent.Newf("account %s is already defined", e.ID)
		}
		s, ok := j.taxpayers[e.Taxpayer]
		if !ok {
			return nil, cite.ErrBadReference.Newf("account %s: taxpayer %s not defined earlier in the journal", e.ID, e.Taxpayer)
		}
		return []event.Seq{s}, nil
	case event.DefineSecurity:
		if _, dup := j.securities[e.ID]; dup {
			return nil, cite.ErrInvalidEvent.Newf("security %s is already defined", e.ID)
		}
		return nil, nil
	case event.TickerChange:
		s, err := j.security(e.Security)
		return []event.Seq{s}, err
	case event.Classify:
		s, err := j.security(e.Security)
		return []event.Seq{s}, err
	case event.Buy:
		return j.tradeRefs(e.Account, e.Security)
	case event.Sell:
		return j.tradeRefs(e.Account, e.Security)
	case event.ReturnOfCapital:
		s, err := j.security(e.Security)
		return []event.Seq{s}, err
	case event.Split:
		s, err := j.security(e.Security)
		return []event.Seq{s}, err
	case event.ReinvestedDistribution:
		return j.tradeRefs(e.Account, e.Security)
	case event.FractionalCash:
		return j.tradeRefs(e.Account, e.Security)
	case event.OpeningPool:
		t, ok := j.taxpayers[e.Taxpayer]
		if !ok {
			return nil, cite.ErrBadReference.Newf("opening pool: taxpayer %s not defined earlier in the journal", e.Taxpayer)
		}
		s, err := j.security(e.Security)
		if err != nil || e.Account == "" {
			return []event.Seq{t, s}, err
		}
		a, err := j.accountRef(e.Account)
		if err != nil {
			return nil, err
		}
		if owner := j.owner(a[0]); owner != e.Taxpayer {
			return nil, cite.ErrInvalidEvent.Newf("opening pool for taxpayer %s names account %s, which belongs to %s", e.Taxpayer, e.Account, owner)
		}
		return []event.Seq{t, s, a[0]}, nil
	case event.OpeningLossBalance:
		t, ok := j.taxpayers[e.Taxpayer]
		if !ok {
			return nil, cite.ErrBadReference.Newf("opening loss balance: taxpayer %s not defined earlier in the journal", e.Taxpayer)
		}
		return []event.Seq{t}, nil
	case event.T3Slip:
		t, ok := j.taxpayers[e.Taxpayer]
		if !ok {
			return nil, cite.ErrBadReference.Newf("t3_slip: taxpayer %s not defined earlier in the journal", e.Taxpayer)
		}
		if e.Security == "" {
			return []event.Seq{t}, nil
		}
		s, err := j.security(e.Security)
		return []event.Seq{t, s}, err
	case event.FXConversion:
		return j.accountRef(e.Account)
	case event.ForeignCashReceipt:
		return j.accountRef(e.Account)
	case event.ForeignCashPayment:
		return j.accountRef(e.Account)
	case event.OpeningForeignCash:
		return j.accountRef(e.Account)
	case event.ForeignCashTransfer:
		from, err := j.accountRef(e.FromAccount)
		if err != nil {
			return nil, err
		}
		to, err := j.accountRef(e.ToAccount)
		if err != nil {
			return nil, err
		}
		if a, b := j.owner(from[0]), j.owner(to[0]); a != b {
			return nil, cite.ErrInvalidEvent.Newf("transfer from %s (taxpayer %s) to %s (taxpayer %s): a foreign_cash_transfer moves cash between one taxpayer's own accounts (decision 0034)",
				e.FromAccount, a, e.ToAccount, b)
		}
		return append(from, to...), nil
	case event.Reorganization:
		secs := []event.SecurityID{e.Security}
		for _, r := range e.Receive {
			secs = append(secs, r.Security)
		}
		return j.securityRefs(secs)
	case event.SpinOff:
		return j.securityRefs([]event.SecurityID{e.Security, e.Receive.Security})
	case event.ElectedTransfer:
		refs, err := j.accountRef(e.Account)
		if err != nil {
			return nil, err
		}
		secs := []event.SecurityID{e.Security}
		for _, r := range e.Receive {
			secs = append(secs, r.Security)
		}
		s, err := j.securityRefs(secs)
		return append(refs, s...), err
	case event.SpinOffElection:
		target, err := j.electionRefs(e.Kind(), e.Taxpayer, e.SpinOff)
		if err != nil {
			return nil, err
		}
		so, ok := j.entries[target[1]-1].Event.(event.SpinOff)
		if !ok {
			return nil, cite.ErrBadReference.Newf("spin_off_election: seq %d is not a spin_off", e.SpinOff)
		}
		if e.Year < so.Date.Year() {
			return nil, cite.ErrInvalidEvent.Newf("spin_off_election: year %d is before the spin-off (%s); the election is filed with that year's return or a later one", e.Year, so.Date)
		}
		return target, nil
	case event.RolloverElectionOut:
		target, err := j.electionRefs(e.Kind(), e.Taxpayer, e.Reorganization)
		if err != nil {
			return nil, err
		}
		r, ok := j.entries[target[1]-1].Event.(event.Reorganization)
		if !ok || (r.Route != event.Route851 && r.Route != event.Route8515) {
			return nil, cite.ErrBadReference.Newf("rollover_election_out: seq %d is not a reorganization under route 85.1 or 85.1(5)", e.Reorganization)
		}
		return target, nil
	case event.RegisteredRepurchaseDeclaration:
		target, ok := j.Get(e.Sale)
		if !ok || j.reversed[e.Sale] {
			return nil, cite.ErrBadReference.Newf("declaration: sale %d does not exist or is reversed", e.Sale)
		}
		if !canLose(target.Event) {
			return nil, cite.ErrBadReference.Newf("declaration: seq %d is a %s, not a sell or a reorganization that can realize a loss", e.Sale, target.Event.Kind())
		}
		if d, dup := j.declared[e.Sale]; dup {
			return nil, cite.ErrInvalidEvent.Newf("sale %d already has a declaration (seq %d); reverse it first", e.Sale, d)
		}
		return []event.Seq{e.Sale}, nil
	case event.Reversal:
		target, ok := j.Get(e.Target)
		if !ok {
			return nil, cite.ErrBadReference.Newf("reversal: seq %d does not exist", e.Target)
		}
		if j.reversed[e.Target] {
			return nil, cite.ErrBadReference.Newf("reversal: seq %d is already reversed", e.Target)
		}
		if target.Event.Kind() == event.KindReversal {
			return nil, cite.ErrBadReference.Newf("reversal: seq %d is itself a reversal", e.Target)
		}
		if n := j.refCount[e.Target]; n > 0 {
			return nil, cite.ErrBadReference.Newf("reversal: seq %d is still referenced by %d active event(s); reverse those first", e.Target, n)
		}
		return nil, nil
	default:
		return nil, cite.ErrUnsupportedEvent.Newf("event kind %q", e.Kind())
	}
}

// canLose reports whether e can realize a capital loss that rule 4 tests:
// a sell, a taxable exchange, or an 85.1 exchange a taxpayer may elect out
// of (decision 0047 point 4).
func canLose(e event.Event) bool {
	switch e := e.(type) {
	case event.Sell:
		return true
	case event.Reorganization:
		return e.Route == event.RouteTaxable || e.Route == event.Route851 || e.Route == event.Route8515
	}
	return false
}

func (j *Journal) security(id event.SecurityID) (event.Seq, error) {
	s, ok := j.securities[id]
	if !ok {
		return 0, cite.ErrUnknownSecurity.Newf("security %s not defined earlier in the journal", id)
	}
	return s, nil
}

func (j *Journal) securityRefs(ids []event.SecurityID) ([]event.Seq, error) {
	var refs []event.Seq
	for _, id := range ids {
		s, err := j.security(id)
		if err != nil {
			return nil, err
		}
		refs = append(refs, s)
	}
	return refs, nil
}

// electionRefs checks that taxpayer tp is defined, target is an active
// event, and tp has no active election of kind k on it. It returns the
// taxpayer's and the target's seqs.
func (j *Journal) electionRefs(k event.Kind, tp event.TaxpayerID, target event.Seq) ([]event.Seq, error) {
	t, ok := j.taxpayers[tp]
	if !ok {
		return nil, cite.ErrBadReference.Newf("%s: taxpayer %s not defined earlier in the journal", k, tp)
	}
	if _, ok := j.Get(target); !ok || j.reversed[target] {
		return nil, cite.ErrBadReference.Newf("%s: seq %d does not exist or is reversed", k, target)
	}
	if s, dup := j.elections[election{k, target, tp}]; dup {
		return nil, cite.ErrInvalidEvent.Newf("%s: taxpayer %s already made this election on seq %d (seq %d); reverse it first", k, tp, target, s)
	}
	return []event.Seq{t, target}, nil
}

func (j *Journal) tradeRefs(acct event.AccountID, sec event.SecurityID) ([]event.Seq, error) {
	a, err := j.accountRef(acct)
	if err != nil {
		return nil, err
	}
	s, err := j.security(sec)
	if err != nil {
		return nil, err
	}
	return append(a, s), nil
}

func (j *Journal) accountRef(acct event.AccountID) ([]event.Seq, error) {
	a, ok := j.accounts[acct]
	if !ok {
		return nil, cite.ErrBadReference.Newf("account %s not defined earlier in the journal", acct)
	}
	return []event.Seq{a}, nil
}

// owner returns the taxpayer of the account defined at seq.
func (j *Journal) owner(seq event.Seq) event.TaxpayerID {
	return j.entries[seq-1].Event.(event.DefineAccount).Taxpayer
}

// apply updates derived state after a successful append.
func (j *Journal) apply(seq event.Seq, e event.Event, refs []event.Seq) {
	if len(refs) > 0 {
		j.refsOf[seq] = refs
		for _, r := range refs {
			j.refCount[r]++
		}
	}
	switch e := e.(type) {
	case event.AttestAccountLocation:
		j.attested[e.Definition] = true
	case event.AttestSecuritySFP:
		j.attested[e.Definition] = true
	case event.DefineTaxpayer:
		j.taxpayers[e.ID] = seq
		if e.SpouseOf != "" {
			j.spouse[e.ID] = e.SpouseOf
			j.spouse[e.SpouseOf] = e.ID
		}
	case event.DefineAccount:
		j.accounts[e.ID] = seq
	case event.DefineSecurity:
		j.securities[e.ID] = seq
	case event.RegisteredRepurchaseDeclaration:
		j.declared[e.Sale] = seq
	case event.SpinOffElection:
		j.elections[election{e.Kind(), e.SpinOff, e.Taxpayer}] = seq
	case event.RolloverElectionOut:
		j.elections[election{e.Kind(), e.Reorganization, e.Taxpayer}] = seq
	case event.Reversal:
		j.unapply(e.Target)
	}
}

// unapply removes the effects of the event at target, which is being
// reversed.
func (j *Journal) unapply(target event.Seq) {
	j.reversed[target] = true
	for _, r := range j.refsOf[target] {
		j.refCount[r]--
	}
	delete(j.refsOf, target)
	switch e := j.entries[target-1].Event.(type) {
	case event.AttestAccountLocation:
		delete(j.attested, e.Definition)
	case event.AttestSecuritySFP:
		delete(j.attested, e.Definition)
	case event.DefineTaxpayer:
		delete(j.taxpayers, e.ID)
		if e.SpouseOf != "" {
			delete(j.spouse, e.ID)
			delete(j.spouse, e.SpouseOf)
		}
	case event.DefineAccount:
		delete(j.accounts, e.ID)
	case event.DefineSecurity:
		delete(j.securities, e.ID)
	case event.RegisteredRepurchaseDeclaration:
		delete(j.declared, e.Sale)
	case event.SpinOffElection:
		delete(j.elections, election{e.Kind(), e.SpinOff, e.Taxpayer})
	case event.RolloverElectionOut:
		delete(j.elections, election{e.Kind(), e.Reorganization, e.Taxpayer})
	}
}

// Len returns the number of entries, including reversed ones and reversals.
func (j *Journal) Len() int { return len(j.entries) }

// Head returns the hash of the last entry, or the zero hash if empty.
func (j *Journal) Head() Hash {
	if len(j.entries) == 0 {
		return Hash{}
	}
	return j.entries[len(j.entries)-1].Hash
}

// Get returns the entry at seq.
func (j *Journal) Get(seq event.Seq) (Entry, bool) {
	if seq < 1 || int(seq) > len(j.entries) {
		return Entry{}, false
	}
	return j.entries[seq-1], true
}

// Entries returns a copy of every entry in sequence order.
func (j *Journal) Entries() []Entry { return append([]Entry(nil), j.entries...) }

// IsReversed reports whether the event at seq has been reversed.
func (j *Journal) IsReversed(seq event.Seq) bool { return j.reversed[seq] }

// Active returns, in sequence order, the entries that count for computation:
// everything except reversed events and the reversals themselves.
func (j *Journal) Active() []Entry {
	var out []Entry
	for _, e := range j.entries {
		if j.reversed[e.Seq] || e.Event.Kind() == event.KindReversal {
			continue
		}
		out = append(out, e)
	}
	return out
}

func chain(prev Hash, seq event.Seq, enc []byte) Hash {
	h := sha256.New()
	h.Write(prev[:])
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(seq))
	h.Write(b[:])
	h.Write(enc)
	var out Hash
	copy(out[:], h.Sum(nil))
	return out
}

// Verify recomputes the hash chain of entries (as returned by Entries or
// read back from storage) and reports ErrTampered on any mismatch, gap or
// reordering.
func Verify(entries []Entry) error {
	var prev Hash
	for i, e := range entries {
		want := event.Seq(i + 1)
		if e.Seq != want {
			return fmt.Errorf("%w: entry %d has seq %d, want %d", ErrTampered, i, e.Seq, want)
		}
		if e.PrevHash != prev {
			return fmt.Errorf("%w: seq %d prev-hash mismatch", ErrTampered, e.Seq)
		}
		b, err := eventfile.Encode(e.Event)
		if err != nil {
			return fmt.Errorf("journal: encoding seq %d: %w", e.Seq, err)
		}
		if chain(prev, e.Seq, b) != e.Hash {
			return fmt.Errorf("%w: seq %d content hash mismatch", ErrTampered, e.Seq)
		}
		prev = e.Hash
	}
	return nil
}
