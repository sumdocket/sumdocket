package event

import "github.com/sumdocket/sumdocket/cite"

// deferredKinds maps event kinds that 04 §4 / 05 define but the engine does
// not implement (or spells differently) to an explanation, so the refusal
// can say why.
var deferredKinds = map[string]string{
	"drip":                      "enter a DRIP purchase as a buy with commission 0 (decision 0020)",
	"consolidation":             "enter a consolidation as a split with new < old",
	"rollover_51":               "enter it as a reorganization with route 51 (decision 0046)",
	"rollover_85_1":             "enter it as a reorganization with route 85.1 or 85.1(5) (decision 0046)",
	"rollover_86":               "enter it as a reorganization with route 86 (decision 0046)",
	"rollover_87":               "enter it as a reorganization with route 87 (decision 0046)",
	"rollover_85":               "enter it as an elected_transfer (decision 0048)",
	"option_buy":                "05 rule 14 (v0.2)",
	"option_write":              "05 rule 14 (v0.2)",
	"option_exercise":           "05 rule 14 (v0.2)",
	"option_expiry":             "05 rule 14 (v0.2)",
	"option_assignment":         "05 rule 14 (v0.2)",
	"worthless_shares_election": "05 rule 15 (v0.2)",
	"gift":                      "05 rule 16 (v0.3)",
	"spousal_rollover":          "05 rule 16 (v0.3)",
	"death":                     "05 rule 16 (v0.3)",
	"emigration":                "05 rule 16 (v0.3)",
	"reserve":                   "05 rule 22 (v0.3)",
	"employee_shares":           "05 rule 18 extension boundary",
	"flow_through_shares":       "05 rule 18 extension boundary",
	"partnership_interest":      "05 rule 18 extension boundary",
	"segregated_fund":           "05 rule 18 extension boundary",
	"transfer":                  "not specified for v0.1-core",
}

// CheckKind accepts supported kinds and refuses everything else with
// E.SCOPE.UNSUPPORTED_EVENT, naming the kind.
func CheckKind(k string) error {
	for _, v := range kinds {
		if string(v) == k {
			return nil
		}
	}
	if why, ok := deferredKinds[k]; ok {
		return cite.ErrUnsupportedEvent.Newf("event kind %q is not supported: %s", k, why)
	}
	return cite.ErrUnsupportedEvent.Newf("unknown event kind %q", k)
}
