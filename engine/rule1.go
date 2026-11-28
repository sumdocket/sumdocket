package engine

import (
	"maps"
	"slices"

	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/event"
	"github.com/sumdocket/sumdocket/ledger"
)

// Rule 1: classification precedes ACB (05 rule 1; ITA 39(1), 9;
// decision 0005). Capital vs business is a user input. The engine never
// infers it and has no default.

// checkClassifications stops the computation if a security that has any
// trade in the journal has disagreeing classify events. Classify events
// have no date, so the engine cannot tell which trades each one covers
// (decision 0005, point 6).
func (s *state) checkClassifications() error {
	for _, sec := range slices.Sorted(maps.Keys(s.ctx.classifications)) {
		if !s.traded[sec] {
			continue
		}
		list := s.ctx.classifications[sec]
		for _, c := range list[1:] {
			if c.Classification != list[0].Classification {
				return cite.ErrClassificationChange.Newf(
					"security %s is classified %s at seq %d and %s at seq %d; reverse the wrong classify event",
					sec, list[0].Classification, list[0].Seq, c.Classification, c.Seq)
			}
		}
	}
	return nil
}

// classifyAll records the classification of every known trade: its
// per-event override, otherwise its security's classification.
func (s *state) classifyAll() error {
	for _, it := range s.items {
		t, ok := tradeOf(it.entry.Event)
		if fc, isFraction := it.entry.Event.(event.FractionalCash); isFraction {
			t, ok = event.Trade{Account: fc.Account, Security: fc.Security}, true
		}
		if !ok {
			continue
		}
		cls := t.Classification
		if cls == "" {
			list := s.ctx.classifications[t.Security]
			if len(list) == 0 {
				return cite.ErrMissingClassification.Newf(
					"seq %d: security %s has no classification and the event has no override", it.entry.Seq, t.Security)
			}
			cls = list[0].Classification // all entries agree (checkClassifications)
		}
		s.classOf[it.entry.Seq] = cls
	}
	return nil
}

// capital reports whether a trade belongs in the capital ledger. A
// business trade is recorded as excluded instead.
func (s *state) capital(it item, t event.Trade) bool {
	if s.classOf[it.entry.Seq] == event.Business {
		s.exclude(it, t)
		return false
	}
	return true
}

// isBusiness reports whether a security's own classification is business.
// All of its classify events agree (checkClassifications).
func (c context) isBusiness(sec event.SecurityID) bool {
	list := c.classifications[sec]
	return len(list) > 0 && list[0].Classification == event.Business
}

// exclude lists a business-classified trade outside the capital ledger.
func (s *state) exclude(it item, t event.Trade) {
	s.excluded = append(s.excluded, ledger.Excluded{
		Seq:      it.entry.Seq,
		Date:     it.date,
		Event:    string(it.entry.Event.Kind()),
		Taxpayer: s.ctx.accountOwner[t.Account],
		Security: t.Security,
		Reasons:  []cite.Code{cite.ClassBusinessExcluded},
	})
}
