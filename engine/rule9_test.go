package engine

import (
	"testing"

	"github.com/sumdocket/sumdocket/cite"
)

// Until the engine applies a corporate-action kind it refuses the journal
// rather than ignoring the event.
func TestCorporateActionsNotYetAppliedAreRefused(t *testing.T) {
	in := defs + `{"kind":"define_security","id":"S2","issuer":"Y","class":"common","currency":"CAD"}
{"kind":"reorganization","route":"85.1","security":"S1","date":"2025-06-02","currency":"CAD","receive":[{"security":"S2","units_per_old":"1"}],"attest":"circular"}
`
	res, err := Compute(load(t, in), dt(t, "2025-12-31"), nil)
	if !cite.IsCode(err, cite.ErrUnsupportedEvent) || res != nil {
		t.Errorf("res = %v, err = %v; want nil, %s", res, err, cite.ErrUnsupportedEvent)
	}
}
