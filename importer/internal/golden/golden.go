// Package golden runs importer fixtures: directories holding an export, a
// map file (map.txt), and the expected proposed events (events.jsonl) and
// review report (report.txt).
package golden

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sumdocket/sumdocket/eventfile"
	"github.com/sumdocket/sumdocket/importer"
)

// Read returns the contents of dir/name.
func Read(t testing.TB, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Run imports every directory matching pattern with imp and compares the
// result with its goldens.
func Run(t *testing.T, pattern string, imp func(dir string, m *importer.Map) (*importer.Proposal, error)) {
	dirs, err := filepath.Glob(pattern)
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no fixtures match %s: %v", pattern, err)
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			m, err := importer.ParseMap(strings.NewReader(Read(t, dir, "map.txt")))
			if err != nil {
				t.Fatal(err)
			}
			p, err := imp(dir, m)
			if err != nil {
				t.Fatal(err)
			}
			var ev, rep bytes.Buffer
			if err := p.WriteEvents(&ev); err != nil {
				t.Fatal(err)
			}
			if err := p.WriteReport(&rep); err != nil {
				t.Fatal(err)
			}
			if want := Read(t, dir, "events.jsonl"); ev.String() != want {
				t.Errorf("events differ:\n--- got ---\n%s--- want ---\n%s", ev.String(), want)
			}
			if want := Read(t, dir, "report.txt"); rep.String() != want {
				t.Errorf("report differs:\n--- got ---\n%s--- want ---\n%s", rep.String(), want)
			}
		})
	}
}

// CheckLoads fails unless every proposed event is one load accepts.
func CheckLoads(t testing.TB, p *importer.Proposal) {
	t.Helper()
	var b bytes.Buffer
	if err := p.WriteEvents(&b); err != nil {
		t.Fatal(err)
	}
	if _, err := eventfile.ReadAll(&b); err != nil {
		t.Fatalf("proposed events do not load: %v", err)
	}
}

// Mutate returns n deterministic corruptions of seed (bytes replaced,
// deleted or inserted from alphabet), for robustness tests that run in CI.
func Mutate(seed []byte, n int, alphabet string) [][]byte {
	var out [][]byte
	x := uint64(len(seed)) + 1
	next := func(k int) int { // xorshift: no shared state, same sequence on every platform
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		return int(x % uint64(k))
	}
	for range n {
		s := bytes.Clone(seed)
		for range 1 + next(6) {
			if len(s) == 0 {
				break
			}
			i := next(len(s))
			switch next(3) {
			case 0:
				s[i] = alphabet[next(len(alphabet))]
			case 1:
				s = append(s[:i], s[i+1:]...)
			default:
				s = append(s[:i], append([]byte{alphabet[next(len(alphabet))]}, s[i:]...)...)
			}
		}
		out = append(out, s)
	}
	return out
}
