package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/fx"
)

// valetURL is the Bank of Canada's daily exchange rates for every currency,
// from the first day of the current daily series (decision 0039).
const valetURL = "https://www.bankofcanada.ca/valet/observations/group/FX_RATES_DAILY/json?start_date=2017-01-03"

// maxRatesFile bounds a download; the full group from 2017 is about 4 MB.
const maxRatesFile = 64 << 20

// ratesFiles collects repeated -rates flags.
type ratesFiles []string

func (r *ratesFiles) String() string     { return strings.Join(*r, ",") }
func (r *ratesFiles) Set(v string) error { *r = append(*r, v); return nil }

func ratesFlag(fs *flag.FlagSet) *ratesFiles {
	var r ratesFiles
	fs.Var(&r, "rates", "Bank of Canada rates file; repeatable (get one with: sumdocket rates fetch)")
	return &r
}

// readRates reads and merges the rates files. With none, it returns a nil
// table, which is enough when every amount is in CAD.
func readRates(paths []string) (*fx.Table, []*fx.File, error) {
	var files []*fx.File
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		f, err := fx.Read(path, bytes.NewReader(b))
		if err != nil {
			return nil, nil, err
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return nil, nil, nil
	}
	t, err := fx.Merge(files...)
	return t, files, err
}

// ratesCmd runs "rates fetch", the only command that uses the network
// (decision 0039).
func ratesCmd(args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "fetch" {
		return fmt.Errorf("%w: expected \"rates fetch\"", errUsage)
	}
	fs := flag.NewFlagSet("rates fetch", flag.ContinueOnError)
	out := fs.String("out", "boc-fx-rates.json", "file to save the rates to")
	if err := parse(fs, args[1:], 0); err != nil {
		return err
	}
	f, err := fetchRates(&http.Client{Timeout: 2 * time.Minute}, valetURL, *out)
	if err != nil {
		return err
	}
	var latest date.Date
	for _, c := range f.Currencies() {
		if _, last, _ := f.Coverage(c); last.After(latest) {
			latest = last
		}
	}
	_, err = fmt.Fprintf(stdout, "saved %s: Bank of Canada daily exchange rates for %d currencies, up to %s\n"+
		"sha256 %s\nuse it with: -rates %s\n"+
		"Source: Bank of Canada, reproduced under its terms of use <https://www.bankofcanada.ca/terms/>.\n",
		*out, len(f.Currencies()), latest, f.SHA256, *out)
	return err
}

// fetchRates downloads the rates from url, checks them with the same reader
// -rates uses, and only then replaces out. A failure leaves out untouched.
func fetchRates(client *http.Client, url, out string) (*fx.File, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("downloading Bank of Canada rates: %w", err)
	}
	defer func() { _ = resp.Body.Close() }() // the body has been read; a close error changes nothing
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading Bank of Canada rates: %s from %s", resp.Status, url)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRatesFile))
	if err != nil {
		return nil, fmt.Errorf("downloading Bank of Canada rates: %w", err)
	}
	f, err := fx.Read(out, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), ".boc-fx-*.json")
	if err != nil {
		return nil, err
	}
	_, err = tmp.Write(body)
	err = errors.Join(err, tmp.Chmod(0o644), tmp.Close()) // public data: readable like any downloaded file
	if err == nil {
		err = os.Rename(tmp.Name(), out)
	}
	if err != nil {
		return nil, errors.Join(err, os.Remove(tmp.Name()))
	}
	return f, nil
}
