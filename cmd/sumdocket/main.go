// Command sumdocket is the command-line interface to the Sumdocket engine.
//
//	sumdocket init <db>                         create an empty journal file
//	sumdocket load <db> <events.jsonl>          append events (docs/event-file-format.md)
//	sumdocket ledger -as-of YYYY-MM-DD [-rates FILE]... <db>
//	                                            print the capital ledger
//	sumdocket year -as-of YYYY-MM-DD -taxpayer ID -year YYYY [-rates FILE]... [-schedule3] <db>
//	                                            print one taxpayer's year summary
//	sumdocket rates fetch [-out FILE]           download Bank of Canada exchange rates
//	sumdocket import -format questrade|wealthsimple|mapped [-schema FILE] -map FILE -out FILE <export>
//	                                            propose events from a broker export, for review
//	sumdocket version                           print the version, commit and rule packs
//
// It never reads the clock: the as-of date is always given explicitly
// (decision 0004). Only "rates fetch" uses the network (decision 0039).
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/engine"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/fx"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
	"github.com/sumdocket/sumdocket/store"
)

const usage = `usage:
  sumdocket init <db>
  sumdocket load <db> <events.jsonl>
  sumdocket ledger -as-of YYYY-MM-DD [-rates FILE]... <db>
  sumdocket year -as-of YYYY-MM-DD -taxpayer ID -year YYYY [-rates FILE]... [-schedule3] <db>
  sumdocket rates fetch [-out FILE]
  sumdocket import -format questrade|wealthsimple|mapped [-schema FILE] -map FILE -out FILE <export>
  sumdocket version`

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
	case args[0] == "rates":
		err = ratesCmd(args[1:], stdout)
	case args[0] == "import":
		err = importCmd(args[1:], stdout)
	case args[0] == "version":
		err = versionCmd(args[1:], stdout)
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
	ratesPaths := ratesFlag(fs)
	if err := parse(fs, args, 1); err != nil {
		return err
	}
	when, err := requiredAsOf(*asOf)
	if err != nil {
		return err
	}
	rates, files, err := readRates(*ratesPaths)
	if err != nil {
		return err
	}
	entries, err := readJournal(fs.Arg(0))
	if err != nil {
		return err
	}
	res, err := engine.Compute(entries, when, rates)
	if err != nil {
		return err
	}
	return writeLedger(stdout, res, files)
}

func yearCmd(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("year", flag.ContinueOnError)
	asOf := asOfFlag(fs)
	taxpayer := fs.String("taxpayer", "", "taxpayer ID (required)")
	year := fs.Int("year", 0, "tax year, YYYY (required)")
	schedule3 := fs.Bool("schedule3", false, "print only the Schedule 3 lines")
	ratesPaths := ratesFlag(fs)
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
	rates, _, err := readRates(*ratesPaths)
	if err != nil {
		return err
	}
	entries, err := readJournal(fs.Arg(0))
	if err != nil {
		return err
	}
	sum, err := engine.Summarize(entries, when, rates, event.TaxpayerID(*taxpayer), *year)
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

// writeLedger prints res for people: the rates files used, one table per
// pool and per foreign cash pool, the excluded events, and a legend that
// expands every reason code into its citations. Amounts are rounded to
// cents for display only; exact values are kept by the engine (decision
// 0015).
func writeLedger(w io.Writer, res *ledger.Result, files []*fx.File) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Capital ledger as of %s. Amounts in CAD, shown rounded to cents.\n", res.AsOf)
	if res.Provisional {
		b.WriteString("PROVISIONAL: a superficial-loss window is still open at this date; rows marked provisional can change.\n")
	}
	writeRatesFiles(&b, res, files)
	var used []cite.Code
	for _, p := range res.Pools {
		fmt.Fprintf(&b, "\n%s  %s", p.Taxpayer, p.Security)
		if p.Ticker != "" {
			fmt.Fprintf(&b, " (%s)", p.Ticker)
		}
		fmt.Fprintf(&b, "  units %s  ACB %s\n", p.Units, p.ACB.Cents())
		used = append(used, writeRows(&b, p.Rows)...)
	}
	if len(res.Cash) > 0 {
		b.WriteString("\nForeign cash (units are amounts of the currency; ACB in CAD)\n")
		for _, c := range res.Cash {
			fmt.Fprintf(&b, "\n%s  %s  units %s  ACB %s\n", c.Taxpayer, c.Currency, c.Units, c.ACB.Cents())
			used = append(used, writeRows(&b, c.Rows)...)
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

// writeRows prints one pool's rows, with an "fx" column only when a row was
// translated, and the rows' notes. It returns the reason codes used.
func writeRows(b *strings.Builder, rs []ledger.Row) []cite.Code {
	withFX := slices.ContainsFunc(rs, func(r ledger.Row) bool { return r.FX != nil })
	header := []string{"seq", "date", "event", "units", "ACB change", "units after", "ACB after",
		"gain/loss", "denied", "allowed", "status"}
	if withFX {
		header = append(header, "fx")
	}
	rows := [][]string{append(header, "reasons")}
	var used []cite.Code
	for _, r := range rs {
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
		row := []string{fmt.Sprint(r.Seq), r.Date.String(), r.Event, units,
			r.ACBDelta.Cents(), r.UnitsAfter.String(), r.ACBAfter.Cents(),
			gain, denied, allowed, string(r.Status)}
		if withFX {
			row = append(row, fxCell(r.FX))
		}
		rows = append(rows, append(row, joinCodes(r.Reasons)))
		used = append(used, r.Reasons...)
	}
	table(b, rows)
	for _, r := range rs {
		if r.Note != "" {
			fmt.Fprintf(b, "  note on seq %d: %s\n", r.Seq, r.Note)
		}
	}
	return used
}

// fxCell shows the rate a row used and the date it was published.
func fxCell(tr *fx.Translation) string {
	if tr == nil {
		return ""
	}
	return fmt.Sprintf("%s %s on %s", tr.Currency, tr.Rate, tr.ObservedDate)
}

// writeRatesFiles lists the rates files given, each with its SHA-256 and the
// coverage of the currencies the ledger used (slice D plan §1.3).
func writeRatesFiles(b *strings.Builder, res *ledger.Result, files []*fx.File) {
	if len(files) == 0 {
		return
	}
	usedCurrencies := map[string]bool{}
	for _, p := range res.Pools {
		for _, r := range p.Rows {
			if r.FX != nil {
				usedCurrencies[r.FX.Currency] = true
			}
		}
	}
	for _, c := range res.Cash {
		for _, r := range c.Rows {
			if r.FX != nil {
				usedCurrencies[r.FX.Currency] = true
			}
		}
	}
	b.WriteString("\nRates files (Bank of Canada daily rates)\n")
	rows := [][]string{{"file", "sha256", "coverage of the currencies used"}}
	for _, f := range files {
		var coverage []string
		for _, c := range slices.Sorted(maps.Keys(usedCurrencies)) {
			if first, last, ok := f.Coverage(c); ok {
				coverage = append(coverage, fmt.Sprintf("%s %s to %s", c, first, last))
			}
		}
		rows = append(rows, []string{f.Name, f.SHA256, strings.Join(coverage, ", ")})
	}
	table(b, rows)
}

// writeYear prints a year summary for people (05 rules 11-13, 19, 20).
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
	reasons := slices.Clone(sum.Reasons)
	if c := sum.Currency; c != nil {
		b.WriteString("\nForeign currency gains and losses (ITA 39(1.1): only the net beyond $200 is reported)\n")
		table(&b, [][]string{
			{"currency proceeds", c.Proceeds.Cents()},
			{"gains", c.Gains.Cents()},
			{"losses", c.Losses.Cents()},
			{"net", c.Net.Cents()},
			{"excluded", c.Excluded.Cents()},
			{"reportable", c.Reportable.Cents()},
		})
		fmt.Fprintf(&b, "  note: %s\n  The reportable amount is included in the net gain or loss below.\n", c.Note)
		reasons = append(reasons, c.Reasons...)
	}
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
	if t3 := sum.T3; t3 != nil {
		b.WriteString("\nT3 slips (nothing here changes ACB; box 21 is not in the totals above)\n")
		table(&b, [][]string{{"capital gains (box 21)", t3.CapitalGains.Cents()}})
		if len(t3.Checks) > 0 {
			rows := [][]string{{"seq", "issuer", "security", "box 42", "ROC applied", "status"}}
			for _, c := range t3.Checks {
				rows = append(rows, []string{fmt.Sprint(c.Seq), c.Issuer, string(c.Security), c.Box42.Cents(), c.ROCApplied.Cents(), c.Status})
				reasons = append(reasons, c.Reasons...)
			}
			table(&b, rows)
		}
		fmt.Fprintf(&b, "  note: %s\n", t3.Note)
		reasons = append(reasons, t3.Reasons...)
	}
	if len(sum.DividendsInKind) > 0 {
		b.WriteString("\nDividends in kind (spin-off shares received without the 86.1 election: income to report, not in the totals above)\n")
		rows := [][]string{{"seq", "date", "security", "amount"}}
		for _, d := range sum.DividendsInKind {
			rows = append(rows, []string{fmt.Sprint(d.Seq), d.Date.String(), string(d.Security), d.Amount.Cents()})
			reasons = append(reasons, d.Reasons...)
		}
		table(&b, rows)
	}
	if len(sum.Schedule3) > 0 {
		fmt.Fprintf(&b, "\nSchedule 3 (%d)\n", sum.Year)
		writeSchedule3Lines(&b, sum)
	}
	switch {
	case sum.T1135 != nil:
		f := sum.T1135
		required, part := "no", f.Part
		if f.Required {
			required = "yes"
		}
		b.WriteString("\nT1135 foreign property (cost amount, not market value)\n")
		rows := [][]string{
			{"largest cost amount in the year", f.MaxCostAmount.Cents()},
			{"first reached", f.FirstReached.String()},
			{"form T1135 required", required},
		}
		if part != "" {
			rows = append(rows, []string{"part", part})
		}
		table(&b, rows)
		reasons = append(reasons, f.Reasons...)
	case sum.T1135Refused != nil:
		fmt.Fprintf(&b, "\nT1135 foreign property: not computed. %s: %s\n", sum.T1135Refused.Code, sum.T1135Refused.Message)
	}
	if err := legend(&b, reasons); err != nil {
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
