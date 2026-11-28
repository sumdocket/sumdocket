// Command sumdocket is the command-line interface to the Sumdocket engine.
//
//	sumdocket init <db>                         create an empty journal file
//	sumdocket load <db> <events.jsonl>          append events (docs/event-file-format.md)
//	sumdocket ledger -as-of YYYY-MM-DD <db>     print the capital ledger
//	sumdocket year -as-of YYYY-MM-DD -taxpayer ID -year YYYY [-schedule3] <db>
//	                                            print one taxpayer's year summary
//
// It never uses the network and never reads the clock: the as-of date is
// always given explicitly (decision 0004).
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/engine"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/store"
)

const usage = `usage:
  sumdocket init <db>
  sumdocket load <db> <events.jsonl>
  sumdocket ledger -as-of YYYY-MM-DD <db>
  sumdocket year -as-of YYYY-MM-DD -taxpayer ID -year YYYY [-schedule3] <db>`

// errUsage marks errors that should print the usage text and exit 2.
var errUsage = errors.New("invalid arguments")

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run executes one command and returns the process exit code: 0 on success,
// 1 when the engine or store refuses, 2 on bad arguments.
func run(args []string, stdout, stderr io.Writer) int {
	var err error
	switch {
	case len(args) == 0:
		err = errUsage
	case args[0] == "init":
		err = initCmd(args[1:])
	case args[0] == "load":
		err = loadCmd(args[1:], stdout)
	case args[0] == "ledger":
		err = ledgerCmd(args[1:], stdout)
	case args[0] == "year":
		err = yearCmd(args[1:], stdout)
	default:
		err = fmt.Errorf("%w: unknown command %q", errUsage, args[0])
	}
	// A failed write to stderr cannot be reported anywhere, so it is ignored.
	switch {
	case errors.Is(err, errUsage):
		_, _ = fmt.Fprintf(stderr, "sumdocket: %v\n%s\n", err, usage)
		return 2
	case err != nil:
		_, _ = fmt.Fprintf(stderr, "sumdocket: %v\n", err)
		return 1
	}
	return 0
}

func initCmd(args []string) error {
	if len(args) != 1 {
		return errUsage
	}
	s, err := store.Create(args[0])
	if err != nil {
		return err
	}
	return s.Close()
}

func loadCmd(args []string, stdout io.Writer) (err error) {
	if len(args) != 2 {
		return errUsage
	}
	s, err := store.Open(args[0])
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.Close()) }()

	b, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	events, err := eventfile.ReadAll(bytes.NewReader(b))
	if err != nil {
		return err
	}
	j, err := s.Load()
	if err != nil {
		return err
	}
	first := j.Len() + 1 // the file's line 1 becomes this sequence number
	for i, e := range events {
		if _, err := j.Append(e); err != nil {
			return fmt.Errorf("%s line %d: %w", args[1], i+1, err)
		}
	}
	if err := s.Append(j.Entries()[first-1:]); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "loaded %d events as seq %d-%d\n", len(events), first, j.Len())
	return err
}

func ledgerCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("ledger", flag.ContinueOnError)
	asOf := asOfFlag(fs)
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	when, err := requiredAsOf(*asOf)
	if err != nil {
		return err
	}
	entries, err := readJournal(fs.Arg(0))
	if err != nil {
		return err
	}
	res, err := engine.Compute(entries, when, nil)
	if err != nil {
		return err
	}
	return writeLedger(stdout, res)
}

func yearCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("year", flag.ContinueOnError)
	asOf := asOfFlag(fs)
	taxpayer := fs.String("taxpayer", "", "taxpayer ID (required)")
	year := fs.Int("year", 0, "tax year, YYYY (required)")
	schedule3 := fs.Bool("schedule3", false, "print only the Schedule 3 lines")
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	when, err := requiredAsOf(*asOf)
	if err != nil {
		return err
	}
	if *taxpayer == "" || *year == 0 {
		return fmt.Errorf("%w: -taxpayer and -year are required", errUsage)
	}
	entries, err := readJournal(fs.Arg(0))
	if err != nil {
		return err
	}
	sum, err := engine.Summarize(entries, when, nil, event.TaxpayerID(*taxpayer), *year)
	if err != nil {
		return err
	}
	if *schedule3 {
		return writeSchedule3(stdout, sum)
	}
	return writeYear(stdout, sum)
}

func asOfFlag(fs *flag.FlagSet) *string {
	return fs.String("as-of", "", "date to compute for, YYYY-MM-DD (required)")
}

// parse parses flags and checks the number of positional arguments.
func parse(fs *flag.FlagSet, args []string, positional int) error {
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if fs.NArg() != positional {
		return errUsage
	}
	return nil
}

// requiredAsOf parses the -as-of value; there is no default (decision 0004).
func requiredAsOf(s string) (date.Date, error) {
	if s == "" {
		return date.Date{}, fmt.Errorf("%w: -as-of is required; the engine never assumes today's date (decision 0004)", errUsage)
	}
	d, err := date.Parse(s)
	if err != nil {
		return date.Date{}, fmt.Errorf("%w: -as-of: %v", errUsage, err)
	}
	return d, nil
}

// readJournal opens the store at path and returns its active journal
// entries.
func readJournal(path string) (entries []journal.Entry, err error) {
	s, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, s.Close()) }()
	j, err := s.Load()
	if err != nil {
		return nil, err
	}
	return j.Active(), nil
}

// writeLedger prints res for people: one table per pool, the excluded
// events, and a legend that expands every reason code into its citations.
// Amounts are rounded to cents for display only; exact values are kept by
// the engine (decision 0015).
func writeLedger(w io.Writer, res *ledger.Result) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Capital ledger as of %s. Amounts in CAD, shown rounded to cents.\n", res.AsOf)
	if res.Provisional {
		b.WriteString("PROVISIONAL: a superficial-loss window is still open at this date; rows marked provisional can change.\n")
	}
	var used []cite.Code
	for _, p := range res.Pools {
		fmt.Fprintf(&b, "\n%s  %s", p.Taxpayer, p.Security)
		if p.Ticker != "" {
			fmt.Fprintf(&b, " (%s)", p.Ticker)
		}
		fmt.Fprintf(&b, "  units %s  ACB %s\n", p.Units, p.ACB.Cents())
		rows := [][]string{{"seq", "date", "event", "units", "ACB change", "units after", "ACB after",
			"gain/loss", "denied", "allowed", "status", "reasons"}}
		for _, r := range p.Rows {
			units := ""
			switch {
			case !r.UnitsIn.IsZero():
				units = "+" + r.UnitsIn.String()
			case !r.UnitsOut.IsZero():
				units = "-" + r.UnitsOut.String()
			}
			gain, denied, allowed := "", "", ""
			if d := r.Disposition; d != nil {
				gain, denied, allowed = d.GainLoss.Cents(), d.Denied.Cents(), d.Allowed.Cents()
			}
			rows = append(rows, []string{fmt.Sprint(r.Seq), r.Date.String(), r.Event, units,
				r.ACBDelta.Cents(), r.UnitsAfter.String(), r.ACBAfter.Cents(),
				gain, denied, allowed, string(r.Status), joinCodes(r.Reasons)})
			used = append(used, r.Reasons...)
		}
		table(&b, rows)
		for _, r := range p.Rows {
			if r.Note != "" {
				fmt.Fprintf(&b, "  note on seq %d: %s\n", r.Seq, r.Note)
			}
		}
	}
	if len(res.Excluded) > 0 {
		b.WriteString("\nExcluded from the capital ledger\n")
		rows := [][]string{{"seq", "date", "event", "taxpayer", "security", "reasons"}}
		for _, x := range res.Excluded {
			rows = append(rows, []string{fmt.Sprint(x.Seq), x.Date.String(), x.Event,
				string(x.Taxpayer), string(x.Security), joinCodes(x.Reasons)})
			used = append(used, x.Reasons...)
		}
		table(&b, rows)
	}
	if err := legend(&b, used); err != nil {
		return err
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// writeYear prints a year summary for people (05 rules 12, 19, 20).
func writeYear(w io.Writer, sum *ledger.YearSummary) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Capital gains summary for %s, tax year %d, as of %s. Amounts in CAD, shown rounded to cents.\n",
		sum.Taxpayer, sum.Year, sum.AsOf)
	if sum.Provisional {
		b.WriteString("PROVISIONAL: the year is not over or a superficial-loss window is still open; figures can change.\n")
	}
	b.WriteString("\nDispositions\n")
	rows := [][]string{{"seq", "date", "security", "event", "units", "proceeds", "ACB", "outlays",
		"gain/loss", "denied", "allowed", "status"}}
	for _, d := range sum.Dispositions {
		rows = append(rows, []string{fmt.Sprint(d.Seq), d.Date.String(), string(d.Security), d.Event, d.Units.String(),
			d.Proceeds.Cents(), d.ACBAllocated.Cents(), d.Outlays.Cents(), d.GainLoss.Cents(), d.Denied.Cents(),
			d.Allowed.Cents(), string(d.Status)})
	}
	table(&b, rows)
	b.WriteString("\nTotals\n")
	table(&b, [][]string{
		{"total proceeds", sum.TotalProceeds.Cents()},
		{"gains", sum.TotalGains.Cents()},
		{"losses", sum.TotalLosses.Cents()},
		{"net gain or loss", sum.NetGainOrLoss.Cents()},
		{"inclusion rate", sum.InclusionRate.String()},
		{"taxable capital gain", sum.TaxableCapitalGain.Cents()},
		{"net capital loss", sum.NetCapitalLoss.Cents()},
	})
	if len(sum.EarlierNetCapitalLosses) > 0 {
		b.WriteString("\nEarlier net capital losses (reported, not applied: you choose how to apply them on your return)\n")
		rows := [][]string{{"year", "net capital loss", "source"}}
		for _, l := range sum.EarlierNetCapitalLosses {
			rows = append(rows, []string{fmt.Sprint(l.Year), l.NetCapitalLoss.Cents(), l.Source})
		}
		table(&b, rows)
	}
	if len(sum.Schedule3) > 0 {
		fmt.Fprintf(&b, "\nSchedule 3 (%d)\n", sum.Year)
		writeSchedule3Lines(&b, sum)
	}
	if err := legend(&b, sum.Reasons); err != nil {
		return err
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// writeSchedule3 prints only the Schedule 3 lines, or refuses when the
// year's mapping is not verified (decision 0023).
func writeSchedule3(w io.Writer, sum *ledger.YearSummary) error {
	if len(sum.Schedule3) == 0 {
		return cite.ErrSchedule3Unverified.Newf("no verified Schedule 3 line mapping for %d yet (decision 0023)", sum.Year)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Schedule 3 (%d) for %s, as of %s. Amounts in CAD, shown rounded to cents.\n", sum.Year, sum.Taxpayer, sum.AsOf)
	if sum.Provisional {
		b.WriteString("PROVISIONAL: figures can change.\n")
	}
	writeSchedule3Lines(&b, sum)
	_, err := io.WriteString(w, b.String())
	return err
}

func writeSchedule3Lines(b *strings.Builder, sum *ledger.YearSummary) {
	rows := [][]string{{"line", "amount", "description"}}
	for _, l := range sum.Schedule3 {
		rows = append(rows, []string{l.Line, l.Amount.Cents(), l.Description})
	}
	table(b, rows)
}

// legend expands reason codes into their citations and decision records.
func legend(b *strings.Builder, codes []cite.Code) error {
	if len(codes) == 0 {
		return nil
	}
	b.WriteString("\nReasons\n")
	codes = slices.Clone(codes)
	slices.Sort(codes)
	for _, code := range slices.Compact(codes) {
		r, err := cite.Lookup(code)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "  %s  %s\n", r.Code, r.Summary)
		for _, c := range r.Citations {
			fmt.Fprintf(b, "      %s  <%s>\n", c.Authority, c.URL)
		}
		for _, d := range r.Decisions {
			fmt.Fprintf(b, "      engine choice: %s\n", d)
		}
	}
	return nil
}

// table appends rows (the first is the header) to b as aligned, indented
// columns. Writes go to memory and cannot fail.
func table(b *strings.Builder, rows [][]string) {
	tw := tabwriter.NewWriter(b, 0, 0, 2, ' ', 0)
	for _, r := range rows {
		_, _ = io.WriteString(tw, "  "+strings.Join(r, "\t")+"\n")
	}
	_ = tw.Flush()
}

func joinCodes(codes []cite.Code) string {
	s := make([]string, len(codes))
	for i, c := range codes {
		s[i] = string(c)
	}
	return strings.Join(s, " ")
}
