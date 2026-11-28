-- Sumdocket journal store, schema version 1.
--
-- One SQLite file holds one journal. The events table is the journal itself:
-- append-only, one row per event, each row the event's canonical event-file
-- line (docs/event-file-format.md) plus the SHA-256 hash chain computed by
-- package journal. Nothing derived (pools, ACB, gains) is stored; the ledger
-- is always recomputed from these events.

CREATE TABLE meta (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
) STRICT;

INSERT INTO meta (key, value) VALUES ('schema_version', '1');

CREATE TABLE events (
	seq       INTEGER PRIMARY KEY CHECK (seq > 0), -- journal sequence number
	line      TEXT NOT NULL,                       -- canonical JSON encoding of the event
	prev_hash BLOB NOT NULL,                       -- hash of the previous entry (zeros for seq 1)
	hash      BLOB NOT NULL                        -- SHA-256 over prev_hash, seq and line
) STRICT;

-- Corrections are new reversal events, never edits (decision 0014).
CREATE TRIGGER events_no_update BEFORE UPDATE ON events
BEGIN
	SELECT RAISE(ABORT, 'events are append-only');
END;

CREATE TRIGGER events_no_delete BEFORE DELETE ON events
BEGIN
	SELECT RAISE(ABORT, 'events are append-only');
END;
