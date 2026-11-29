package store

import (
	"bytes"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/date"
	"github.com/sumdocket/sumdocket/engine"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/journal"
	"github.com/sumdocket/sumdocket/ledger"
)

// journalFrom loads a JSON Lines event file into a new journal. ok is false
// if the journal refuses an event (some error fixtures do).
func journalFrom(t *testing.T, path string) (j *journal.Journal, ok bool) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	events, err := eventfile.ReadAll(bytes.NewReader(b))
	if err != nil {
		return nil, false
	}
	j = journal.New()
	for _, e := range events {
		if _, err := j.Append(e); err != nil {
			return nil, false
		}
	}
	return j, true
}

func closeOK(t *testing.T, c io.Closer) {
	t.Helper()
	if err := c.Close(); err != nil {
		t.Error(err)
	}
}

func create(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "journal.db")
	s, err := Create(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeOK(t, s) })
	return s, path
}

func ledgerJSON(t *testing.T, j *journal.Journal) string {
	t.Helper()
	asOf, err := date.Parse("2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	res, err := engine.Compute(j.Active(), asOf, nil)
	if err != nil {
		return "error: " + err.Error()
	}
	var b bytes.Buffer
	if err := ledger.WriteJSON(&b, res); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Every fixture journal survives a round trip through SQLite unchanged: same
// hash chain, same ledger.
func TestFixtureRoundTrip(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "testdata", "fixtures", "*", "events.jsonl"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no fixtures found: %v", err)
	}
	for _, p := range paths {
		t.Run(filepath.Base(filepath.Dir(p)), func(t *testing.T) {
			want, ok := journalFrom(t, p)
			if !ok {
				t.Skip("journal refuses this fixture's events")
			}
			s, path := create(t)
			if err := s.Append(want.Entries()); err != nil {
				t.Fatal(err)
			}
			closeOK(t, s)
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer closeOK(t, s)
			got, err := s.Load()
			if err != nil {
				t.Fatal(err)
			}
			if got.Head() != want.Head() || got.Len() != want.Len() {
				t.Fatalf("journal differs after round trip: len %d vs %d", got.Len(), want.Len())
			}
			if a, b := ledgerJSON(t, got), ledgerJSON(t, want); a != b {
				t.Errorf("ledger differs after round trip:\n%s\nvs\n%s", a, b)
			}
		})
	}
}

// Append adds only entries the store does not have yet, in order.
func TestAppendIsIncremental(t *testing.T) {
	j, ok := journalFrom(t, filepath.Join("..", "testdata", "fixtures", "R2-01-commissions", "events.jsonl"))
	if !ok {
		t.Fatal("fixture did not load")
	}
	s, _ := create(t)
	all := j.Entries()
	if err := s.Append(all[:3]); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(all[3:]); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil || got.Head() != j.Head() {
		t.Fatalf("incremental append: %v", err)
	}
	if err := s.Append(all[2:]); err == nil {
		t.Error("re-appending stored entries must fail")
	}
}

func TestEventsAreAppendOnly(t *testing.T) {
	j, _ := journalFrom(t, filepath.Join("..", "testdata", "fixtures", "R2-01-commissions", "events.jsonl"))
	s, _ := create(t)
	if err := s.Append(j.Entries()); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`UPDATE events SET line = '{}' WHERE seq = 1`,
		`DELETE FROM events WHERE seq = 1`,
	} {
		if _, err := s.db.Exec(stmt); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: err = %v, want append-only refusal", stmt, err)
		}
	}
}

// Editing the file behind the store's back is detected on load.
func TestTamperingIsDetected(t *testing.T) {
	j, _ := journalFrom(t, filepath.Join("..", "testdata", "fixtures", "R2-01-commissions", "events.jsonl"))
	s, path := create(t)
	if err := s.Append(j.Entries()); err != nil {
		t.Fatal(err)
	}
	closeOK(t, s)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		`DROP TRIGGER events_no_update`,
		`UPDATE events SET line = replace(line, '"1300"', '"9300"') WHERE seq = 6`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	closeOK(t, db)
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeOK(t, s)
	if _, err := s.Load(); !errors.Is(err, journal.ErrTampered) {
		t.Errorf("Load after tampering: err = %v, want journal.ErrTampered", err)
	}
}

func TestOpenRejectsUnknownSchemaVersion(t *testing.T) {
	s, path := create(t)
	if _, err := s.db.Exec(`UPDATE meta SET value = '99' WHERE key = 'schema_version'`); err != nil {
		t.Fatal(err)
	}
	closeOK(t, s)
	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "schema version") {
		t.Errorf("Open(version 99) err = %v", err)
	}
}

func TestCreateRefusesExistingFile(t *testing.T) {
	_, path := create(t)
	if _, err := Create(path); err == nil {
		t.Error("Create over an existing file must fail")
	}
}

func TestOpenRequiresExistingFile(t *testing.T) {
	if _, err := Open(filepath.Join(t.TempDir(), "missing.db")); err == nil {
		t.Error("Open of a missing file must fail, not create one")
	}
}
