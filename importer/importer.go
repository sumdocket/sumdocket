// Package importer turns broker exports into proposed journal events for
// the user to review and then load (decision 0040). An importer never
// appends to a journal.
//
// Every data row of an export ends in exactly one state: mapped to one
// proposed event, skipped (a known row with no ACB effect, counted by
// code), or flagged (needs a human; listed with its row number). Nothing is
// silently dropped. Broker-specific parsers live in subpackages and record
// their rows on a Proposal.
package importer

import (
	"bufio"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
)

// Unverified marks a mapping built from open-source importers or vendor
// notes rather than a real export (decision 0040 point 6). Code using such
// a mapping carries this phrase in a comment naming its source.
const Unverified = "documented, not verified against a real export"

// File identifies the export being imported.
type File struct {
	Name   string // base name
	SHA256 string // of the file's bytes, lowercase hex
}

// NewFile identifies the export at path whose contents are data.
func NewFile(path string, data []byte) File {
	sum := sha256.Sum256(data)
	return File{Name: filepath.Base(path), SHA256: hex.EncodeToString(sum[:])}
}

// Note is a message about one row.
type Note struct {
	Row  int
	Text string
}

type rowState int

const (
	rowMapped rowState = iota + 1
	rowSkipped
	rowFlagged
)

// Proposal collects the outcome of one import.
type Proposal struct {
	File    File
	Events  []event.Event  // mapped rows, in row order, each with its source
	Flags   []Note         // rows that need a decision; nothing was proposed for them
	Notes   []Note         // things to review on mapped rows
	Skipped map[string]int // skipped rows, by broker code or reason

	rows              map[int]rowState
	missingAccounts   map[string]bool
	missingSecurities map[string]bool
}

// NewProposal starts an empty proposal for f.
func NewProposal(f File) *Proposal {
	return &Proposal{
		File:              f,
		Skipped:           map[string]int{},
		rows:              map[int]rowState{},
		missingAccounts:   map[string]bool{},
		missingSecurities: map[string]bool{},
	}
}

// settle records the final state of row. Settling a row twice is a bug in
// the importer, not a property of the data, so it panics.
func (p *Proposal) settle(row int, s rowState) {
	if _, done := p.rows[row]; done {
		panic(fmt.Sprintf("importer: row %d settled twice", row))
	}
	p.rows[row] = s
}

// Map proposes e for row, attaching the row as its source. Further rows
// (the other half of a pair, say) are settled as mapped by the same event.
func (p *Proposal) Map(e event.Event, row int, more ...int) {
	for _, r := range append([]int{row}, more...) {
		p.settle(r, rowMapped)
	}
	p.Events = append(p.Events, event.WithSource(e, event.Source{File: p.File.Name, SHA256: p.File.SHA256, Row: row}))
}

// Skip settles row as skipped under code.
func (p *Proposal) Skip(row int, code string) {
	p.settle(row, rowSkipped)
	p.Skipped[code]++
}

// Flag settles row as needing a decision.
func (p *Proposal) Flag(row int, format string, args ...any) {
	p.settle(row, rowFlagged)
	p.Flags = append(p.Flags, Note{row, fmt.Sprintf(format, args...)})
}

// Note adds a review note to a mapped row.
func (p *Proposal) Note(row int, format string, args ...any) {
	if p.rows[row] != rowMapped {
		panic(fmt.Sprintf("importer: note on row %d, which is not mapped", row))
	}
	p.Notes = append(p.Notes, Note{row, fmt.Sprintf(format, args...)})
}

// RowError is a reason to flag a row.
type RowError string

func (e RowError) Error() string { return string(e) }

// Flagf returns a RowError.
func Flagf(format string, args ...any) error { return RowError(fmt.Sprintf(format, args...)) }

// Settle records the outcome of mapping row: nothing to do when err is nil
// (the row was settled already), a flag when err is a RowError. Any other
// error is a bug in the importer and panics.
func (p *Proposal) Settle(row int, err error) {
	var re RowError
	switch {
	case err == nil:
	case errors.As(err, &re):
		p.Flag(row, "%s", re)
	default:
		panic(fmt.Sprintf("importer: row %d: %v", row, err))
	}
}

// Propose maps row to e if e is valid on its own, so that only events load
// accepts are proposed; otherwise it returns the reason as a RowError.
func (p *Proposal) Propose(e event.Event, row int, more ...int) error {
	if err := event.Check(e); err != nil {
		return Flagf("%v", err)
	}
	p.Map(e, row, more...)
	return nil
}

// MaxSettlementDays is the gap between trade and settlement date beyond
// which a row is flagged (decisions 0041, 0042).
const MaxSettlementDays = 5

// CheckSettlement returns a RowError when settle is before trade or more
// than MaxSettlementDays after it.
func CheckSettlement(trade, settle date.Date) error {
	switch days := settle.DaysSince(trade); {
	case days < 0:
		return Flagf("settlement date %s is before trade date %s", settle, trade)
	case days > MaxSettlementDays:
		return Flagf("settlement date %s is %d days after trade date %s (more than %d)", settle, days, trade, MaxSettlementDays)
	}
	return nil
}

// Unverified notes that row was mapped by a rule from source rather than
// from a real export (decision 0040 point 6).
func (p *Proposal) Unverified(row int, source string) {
	p.Note(row, "%s (from %s)", Unverified, source)
}

// Account resolves a broker account number for row. When it returns false
// the row has been settled: skipped for a registered account, flagged for
// an unknown one.
func (p *Proposal) Account(m *Map, row int, number string) (event.AccountID, bool) {
	switch {
	case m.registered[number]:
		p.Skip(row, "registered account")
		return "", false
	case m.accounts[number] != "":
		return m.accounts[number], true
	}
	p.missingAccounts[number] = true
	p.Flag(row, "account %q is not in the map file", number)
	return "", false
}

// Security resolves a broker symbol for row. When it returns false the row
// has been flagged.
func (p *Proposal) Security(m *Map, row int, symbol string) (event.SecurityID, bool) {
	if id := m.securities[symbol]; id != "" {
		return id, true
	}
	p.missingSecurities[symbol] = true
	p.Flag(row, "symbol %q is not in the map file", symbol)
	return "", false
}

// Unsettled returns the rows among rows that have no outcome. An importer
// calls it with every data row it read; anything returned is a bug, because
// every row must be mapped, skipped or flagged (decision 0040 point 2).
func (p *Proposal) Unsettled(rows []int) []int {
	var out []int
	for _, r := range rows {
		if _, ok := p.rows[r]; !ok {
			out = append(out, r)
		}
	}
	return out
}

// MustSettle panics unless every one of rows has an outcome.
func (p *Proposal) MustSettle(rows []int) {
	if missing := p.Unsettled(rows); len(missing) > 0 {
		panic(fmt.Sprintf("importer: rows %v have no outcome", missing))
	}
}

// Counts returns how many rows were mapped, skipped and flagged.
func (p *Proposal) Counts() (mapped, skipped, flagged int) {
	for _, v := range p.rows {
		switch v {
		case rowMapped:
			mapped++
		case rowSkipped:
			skipped++
		case rowFlagged:
			flagged++
		}
	}
	return mapped, skipped, flagged
}

// WriteEvents writes the proposed events in the event-file format that
// load reads.
func (p *Proposal) WriteEvents(w io.Writer) error {
	return eventfile.WriteAll(w, p.Events)
}

// WriteReport writes the plain-text review report.
func (p *Proposal) WriteReport(w io.Writer) error {
	var b strings.Builder
	m, s, f := p.Counts()
	fmt.Fprintf(&b, "Import of %s (sha256 %s)\n", p.File.Name, p.File.SHA256)
	fmt.Fprintf(&b, "Rows: %d mapped to %d proposed events, %d skipped, %d flagged.\n", m, len(p.Events), s, f)
	notes := func(title string, ns []Note) {
		if len(ns) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n%s\n", title)
		for _, n := range slices.SortedStableFunc(slices.Values(ns), func(a, c Note) int { return cmp.Compare(a.Row, c.Row) }) {
			fmt.Fprintf(&b, "  row %d: %s\n", n.Row, n.Text)
		}
	}
	notes("Flagged rows (nothing was proposed for them; decide each one):", p.Flags)
	notes("Notes on proposed events (review before load):", p.Notes)
	if len(p.Skipped) > 0 {
		b.WriteString("\nSkipped rows (no ACB effect), by code:\n")
		for _, code := range slices.Sorted(maps.Keys(p.Skipped)) {
			fmt.Fprintf(&b, "  %s: %d\n", code, p.Skipped[code])
		}
	}
	if len(p.missingAccounts)+len(p.missingSecurities) > 0 {
		b.WriteString("\nAdd these lines to your map file, then import again:\n")
		for _, a := range slices.Sorted(maps.Keys(p.missingAccounts)) {
			fmt.Fprintf(&b, "  account %s: <journal account id, or registered>\n", a)
		}
		for _, s := range slices.Sorted(maps.Keys(p.missingSecurities)) {
			fmt.Fprintf(&b, "  security %s: <journal security id>\n", s)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// Map links broker identifiers to journal IDs. It is read from a plain-text
// map file the user writes:
//
//	# comments and blank lines are ignored
//	account 11112222: A1
//	account 11113333: registered
//	security ANIE: S1
type Map struct {
	accounts   map[string]event.AccountID
	registered map[string]bool
	securities map[string]event.SecurityID
}

// Registered reports whether the map marks a broker account as registered.
func (m *Map) Registered(number string) bool { return m.registered[number] }

// ParseMap reads a map file. Errors name the line.
func ParseMap(r io.Reader) (*Map, error) {
	m := &Map{accounts: map[string]event.AccountID{}, registered: map[string]bool{}, securities: map[string]event.SecurityID{}}
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		line, _, _ := strings.Cut(sc.Text(), "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if err := m.add(line); err != nil {
			return nil, fmt.Errorf("map line %d: %w", n, err)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("map line %d: %w", n+1, err)
	}
	return m, nil
}

func (m *Map) add(line string) error {
	left, value, ok := strings.Cut(line, ":")
	word, key, ok2 := strings.Cut(strings.TrimSpace(left), " ")
	value = strings.TrimSpace(value)
	if !ok || !ok2 || key == "" || strings.ContainsAny(key, " \t") || value == "" {
		return fmt.Errorf("want \"account <number>: <id>\" or \"security <symbol>: <id>\", got %q", line)
	}
	switch word {
	case "account":
		if m.accounts[key] != "" || m.registered[key] {
			return fmt.Errorf("account %q is mapped twice", key)
		}
		if value == "registered" {
			m.registered[key] = true
			return nil
		}
		if err := event.CheckID("account id", value); err != nil {
			return err
		}
		m.accounts[key] = event.AccountID(value)
	case "security":
		if m.securities[key] != "" {
			return fmt.Errorf("symbol %q is mapped twice", key)
		}
		if value == "registered" {
			return fmt.Errorf("symbol %q: registered applies to accounts, not securities", key)
		}
		if err := event.CheckID("security id", value); err != nil {
			return err
		}
		m.securities[key] = event.SecurityID(value)
	default:
		return fmt.Errorf("unknown entry %q (want account or security)", word)
	}
	return nil
}
