// Package cite holds the closed registries of reason codes and engine error
// codes.
//
// Every computed output carries at least one reason code, and every reason
// code carries the statute, CRA guidance or guide it implements. Codes whose
// behaviour depends on a documented engine choice also link the decision
// record in docs/decisions. Naming follows decision 0016.
package cite

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Kind classifies an authority.
type Kind string

const (
	// Statute is legislation, e.g. the Income Tax Act.
	Statute Kind = "statute"
	// Administrative is CRA administrative guidance, including archived
	// interpretation bulletins. It is never presented as law.
	Administrative Kind = "administrative"
	// Guide is a current CRA guide or web page.
	Guide Kind = "guide"
	// Secondary is commentary by a non-government author. It is never an
	// authority on its own; a reason citing it says so in its summary.
	Secondary Kind = "secondary"
)

// Citation points to one authority.
type Citation struct {
	Authority string // e.g. "ITA 53(1)(f)"
	URL       string
	Kind      Kind
}

// Code is a reason code, e.g. "R04.SL.DENIED".
type Code string

// Reason describes a reason code.
type Reason struct {
	Code      Code
	Summary   string
	Citations []Citation
	// Decisions lists decision records (repo-relative paths) whose engine
	// choices this code depends on.
	Decisions []string
}

// ErrUnknownCode reports a lookup of an unregistered reason code.
var ErrUnknownCode = errors.New("cite: unknown reason code")

// Lookup returns the registered Reason for code.
func Lookup(code Code) (Reason, error) {
	r, ok := reasons[code]
	if !ok {
		return Reason{}, fmt.Errorf("%w: %s", ErrUnknownCode, code)
	}
	return r, nil
}

// AllReasons returns every registered reason, sorted by code.
func AllReasons() []Reason {
	out := make([]Reason, 0, len(reasons))
	for _, r := range reasons {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// Dump renders the registry as stable plain text for review.
func Dump() string {
	var b strings.Builder
	for _, r := range AllReasons() {
		fmt.Fprintf(&b, "%s\n  %s\n", r.Code, r.Summary)
		for _, c := range r.Citations {
			fmt.Fprintf(&b, "  - [%s] %s <%s>\n", c.Kind, c.Authority, c.URL)
		}
		for _, d := range r.Decisions {
			fmt.Fprintf(&b, "  - decision: %s\n", d)
		}
	}
	return b.String()
}
