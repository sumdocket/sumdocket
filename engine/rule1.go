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

// classifyAll records the classification of every event that changes units:
// a trade's per-event override, otherwise its security's classification.
// Opening positions and cash in lieu have no override.
func (s *state) classifyAll() error {
	for _, it := range s.items {
		if secs := corporateSecurities(it.entry.Event); secs != nil {
			cls, err := s.checkCorporateClass(it, secs[0], secs[1:])
			if err != nil {
				return err
			}
			s.classOf[it.entry.Seq] = cls
			continue
		}
		t, ok := tradeOf(it.entry.Event)
		switch e := it.entry.Event.(type) {
		case event.FractionalCash:
			t, ok = event.Trade{Account: e.Account, Security: e.Security}, true
		case event.OpeningPool:
			t, ok = event.Trade{Security: e.Security}, true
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

// checkCorporateClass requires the security given up and every security
// received to be classified, and alike (decision 0046 point 8): units keep
// their classification through a corporate action. It returns that
// classification.
func (s *state) checkCorporateClass(it item, old event.SecurityID, receive []event.SecurityID) (event.Classification, error) {
	class := func(sec event.SecurityID) (event.Classification, error) {
		list := s.ctx.classifications[sec]
		if len(list) == 0 {
			return "", cite.ErrMissingClassification.Newf("seq %d: security %s has no classification", it.entry.Seq, sec)
		}
		return list[0].Classification, nil // all entries agree (checkClassifications)
	}
	want, err := class(old)
	if err != nil {
		return "", err
	}
	for _, r := range receive {
		got, err := class(r)
		if err != nil {
			return "", err
		}
		if got != want {
			return "", cite.ErrReorgClassification.Newf("seq %d: %s is classified %s but %s, received for it, is %s (decision 0046)",
				it.entry.Seq, old, want, r, got)
		}
	}
	return want, nil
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
