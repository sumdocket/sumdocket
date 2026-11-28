// Command sumdocket is the command-line interface to the Sumdocket engine.
//
//	sumdocket init <db>                         create an empty journal file
//	sumdocket load <db> <events.jsonl>          append events (docs/event-file-format.md)
//	sumdocket ledger -as-of YYYY-MM-DD <db>     print the capital ledger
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
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/store"
)

const usage = `usage:
  sumdocket init <db>
  sumdocket load <db> <events.jsonl>
  sumdocket ledger -as-of YYYY-MM-DD <db>`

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

func ledgerCmd(args []string, stdout io.Writer) (err error) {
	fs := flag.NewFlagSet("ledger", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	asOfFlag := fs.String("as-of", "", "date to compute the ledger for, YYYY-MM-DD (required)")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *asOfFlag == "" {
		return fmt.Errorf("%w: -as-of is required; the engine never assumes today's date (decision 0004)", errUsage)
	}
	if fs.NArg() != 1 {
		return errUsage
	}
	asOf, err := date.Parse(*asOfFlag)
	if err != nil {
		return fmt.Errorf("%w: -as-of: %v", errUsage, err)
	}
	s, err := store.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, s.Close()) }()
	j, err := s.Load()
	if err != nil {
		return err
	}
	res, err := engine.Compute(j.Active(), asOf)
	if err != nil {
		return err
	}
	return writeLedger(stdout, res)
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
	if len(used) > 0 {
		b.WriteString("\nReasons\n")
		slices.Sort(used)
		for _, code := range slices.Compact(used) {
			r, err := cite.Lookup(code)
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, "  %s  %s\n", r.Code, r.Summary)
			for _, c := range r.Citations {
				fmt.Fprintf(&b, "      %s  <%s>\n", c.Authority, c.URL)
			}
			for _, d := range r.Decisions {
				fmt.Fprintf(&b, "      engine choice: %s\n", d)
			}
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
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
