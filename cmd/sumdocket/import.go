package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/sumdocket/sumdocket/importer"
	"github.com/sumdocket/sumdocket/importer/mapped"
	"github.com/sumdocket/sumdocket/importer/questrade"
	"github.com/sumdocket/sumdocket/importer/wealthsimple"
)

// importCmd reads a broker export and writes proposed events plus a review
// report for the user to check before running load (decision 0040). It
// never touches a journal.
func importCmd(args []string, stdout io.Writer) error {
	fset := flag.NewFlagSet("import", flag.ContinueOnError)
	format := fset.String("format", "", "questrade, wealthsimple or mapped")
	schemaPath := fset.String("schema", "", "schema file naming the columns (with -format mapped)")
	mapPath := fset.String("map", "", "map file linking broker accounts and symbols to journal IDs")
	out := fset.String("out", "", "proposed events file to write; the review report is written next to it")
	if err := parse(fset, args, 1); err != nil {
		return err
	}
	switch {
	case *format != "questrade" && *format != "wealthsimple" && *format != "mapped":
		return fmt.Errorf("%w: -format must be questrade, wealthsimple or mapped", errUsage)
	case (*format == "mapped") != (*schemaPath != ""):
		return fmt.Errorf("%w: -schema is required with -format mapped, and only then", errUsage)
	case *mapPath == "" || *out == "":
		return fmt.Errorf("%w: -map and -out are required", errUsage)
	}
	exportPath := fset.Arg(0)
	data, err := os.ReadFile(exportPath)
	if err != nil {
		return err
	}
	mapData, err := os.ReadFile(*mapPath)
	if err != nil {
		return err
	}
	m, err := importer.ParseMap(bytes.NewReader(mapData))
	if err != nil {
		return fmt.Errorf("%s: %w", *mapPath, err)
	}
	file := importer.NewFile(exportPath, data)
	var p *importer.Proposal
	switch *format {
	case "questrade":
		p, err = questrade.Import(file, data, m)
	case "wealthsimple":
		p, err = wealthsimple.Import(file, data, m)
	default:
		var schemaData []byte
		if schemaData, err = os.ReadFile(*schemaPath); err != nil {
			return err
		}
		var s *mapped.Schema
		if s, err = mapped.ParseSchema(bytes.NewReader(schemaData)); err != nil {
			return fmt.Errorf("%s: %w", *schemaPath, err)
		}
		p, err = mapped.Import(file, data, s, m)
	}
	if err != nil {
		return err
	}
	report := strings.TrimSuffix(*out, filepath.Ext(*out)) + ".review.txt"
	if err := writeNew(*out, p.WriteEvents); err != nil {
		return err
	}
	if err := writeNew(report, p.WriteReport); err != nil {
		return err
	}
	nm, ns, nf := p.Counts()
	_, err = fmt.Fprintf(stdout, "proposed %d events (%d rows mapped, %d skipped, %d flagged)\n"+
		"wrote %s and %s\nreview both, then run: sumdocket load <db> %s\n",
		len(p.Events), nm, ns, nf, *out, report, *out)
	return err
}

// writeNew creates path, refusing to replace a file that exists: a proposed
// events file may already hold the user's edits.
func writeNew(path string, write func(io.Writer) error) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists; not replacing it", path)
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	return write(f)
}
