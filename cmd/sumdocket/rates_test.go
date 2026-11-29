package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

// serve answers every request with status and body.
func serve(t *testing.T, status int, body []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// Decision 0039: the download is checked with the same reader as -rates and
// saved byte for byte.
func TestFetchRates(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "fx", "testdata", "valet-fxusdcad-2025-01-02-to-15.json"))
	if err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "rates.json")
	f, err := fetchRates(http.DefaultClient, serve(t, http.StatusOK, sample), out)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(out)
	if err != nil || string(saved) != string(sample) {
		t.Fatalf("saved file differs from the download (err %v)", err)
	}
	if first, last, ok := f.Coverage("USD"); !ok || first.String() != "2025-01-02" || last.String() != "2025-01-15" {
		t.Errorf("coverage %s..%s %v", first, last, ok)
	}
}

// A failed or invalid download leaves an existing file untouched.
func TestFetchRatesKeepsOldFileOnFailure(t *testing.T) {
	for name, c := range map[string]struct {
		status int
		body   string
		code   cite.ErrorCode
	}{
		"server error": {http.StatusInternalServerError, "oops", ""},
		"not Valet":    {http.StatusOK, `{"hello":"world"}`, cite.ErrRatesFileInvalid},
	} {
		out := filepath.Join(t.TempDir(), "rates.json")
		if err := os.WriteFile(out, []byte("previous"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := fetchRates(http.DefaultClient, serve(t, c.status, []byte(c.body)), out)
		if err == nil || (c.code != "" && !cite.IsCode(err, c.code)) {
			t.Errorf("%s: err = %v, want a failure %s", name, err, c.code)
		}
		if b, _ := os.ReadFile(out); string(b) != "previous" {
			t.Errorf("%s: existing file was replaced with %q", name, b)
		}
		if leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(out), ".boc-fx-*")); len(leftovers) > 0 {
			t.Errorf("%s: temporary files left behind: %v", name, leftovers)
		}
	}
}

func TestRatesUsage(t *testing.T) {
	for _, args := range [][]string{{"rates"}, {"rates", "pull"}, {"rates", "fetch", "extra"}} {
		if code, _, stderr := runCLI(args...); code != 2 || !strings.Contains(stderr, "usage:") {
			t.Errorf("%v: exit %d, stderr %q; want 2 and usage", args, code, stderr)
		}
	}
}

// A rates file that is missing or invalid stops ledger and year before any
// computation.
func TestBadRatesFile(t *testing.T) {
	code, _, stderr := runCLI("ledger", "-as-of", "2025-12-31", "-rates", filepath.Join(t.TempDir(), "missing.json"), "journal.db")
	if code != 1 || !strings.Contains(stderr, "missing.json") {
		t.Errorf("exit %d, stderr %q; want 1 naming the file", code, stderr)
	}
}
