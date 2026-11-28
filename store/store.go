package store

import (
	"bytes"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"

	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/journal"
)

//go:embed schema.sql
var schema string

// schemaVersion is the version this code reads and writes (schema.sql).
const schemaVersion = "1"

// Store is one journal in one SQLite file.
type Store struct {
	db *sql.DB
}

// Create makes a new store at path. It fails if the file already exists.
func Create(path string) (*Store, error) {
	if _, err := os.Stat(path); err == nil {
		return nil, fmt.Errorf("store: %s already exists", path)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, errors.Join(fmt.Errorf("store: creating schema: %w", err), db.Close())
	}
	return &Store{db: db}, nil
}

// Open opens an existing store and checks its schema version.
func Open(path string) (*Store, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	var version string
	err = db.QueryRow(`SELECT value FROM meta WHERE key = 'schema_version'`).Scan(&version)
	if err == nil && version != schemaVersion {
		err = fmt.Errorf("schema version %q, this build reads %q", version, schemaVersion)
	}
	if err != nil {
		return nil, errors.Join(fmt.Errorf("store: %s: %w", path, err), db.Close())
	}
	return &Store{db: db}, nil
}

// Close closes the store.
func (s *Store) Close() error { return s.db.Close() }

// Append writes journal entries the store does not have yet. The first entry
// must directly follow the last stored one; all are written in one
// transaction.
func (s *Store) Append(entries []journal.Entry) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // no-op after Commit

	var last event.Seq
	if err := tx.QueryRow(`SELECT COALESCE(MAX(seq), 0) FROM events`).Scan(&last); err != nil {
		return err
	}
	for i, e := range entries {
		if want := last + event.Seq(i) + 1; e.Seq != want {
			return fmt.Errorf("store: entry has seq %d, want %d", e.Seq, want)
		}
		line, err := eventfile.Encode(e.Event)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO events (seq, line, prev_hash, hash) VALUES (?, ?, ?, ?)`,
			e.Seq, string(line), e.PrevHash[:], e.Hash[:]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Load reads every stored event, verifies the stored hash chain
// (journal.ErrTampered if the file was edited), and replays the events into
// a new journal, which re-checks every reference.
func (s *Store) Load() (*journal.Journal, error) {
	rows, err := s.db.Query(`SELECT seq, line, prev_hash, hash FROM events ORDER BY seq`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }() // read errors are reported by rows.Err

	var stored []journal.Entry
	for rows.Next() {
		var (
			e          journal.Entry
			line       string
			prev, hash []byte
		)
		if err := rows.Scan(&e.Seq, &line, &prev, &hash); err != nil {
			return nil, err
		}
		if len(prev) != len(e.PrevHash) || len(hash) != len(e.Hash) {
			return nil, fmt.Errorf("%w: seq %d has a malformed hash", journal.ErrTampered, e.Seq)
		}
		copy(e.PrevHash[:], prev)
		copy(e.Hash[:], hash)
		events, err := eventfile.ReadAll(bytes.NewReader([]byte(line)))
		if err != nil || len(events) != 1 {
			return nil, errors.Join(fmt.Errorf("%w: seq %d is not a single valid event", journal.ErrTampered, e.Seq), err)
		}
		e.Event = events[0]
		stored = append(stored, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := journal.Verify(stored); err != nil {
		return nil, err
	}

	j := journal.New()
	for _, e := range stored {
		if _, err := j.Append(e.Event); err != nil {
			return nil, fmt.Errorf("store: replaying seq %d: %w", e.Seq, err)
		}
	}
	return j, nil
}
