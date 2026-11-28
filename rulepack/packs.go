package rulepack

import (
	"github.com/sumdocket/sumdocket/cite"
	"github.com/sumdocket/sumdocket/date"
)

const urlITA54 = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-54.html"

// rulesOneToFour lists 05 rules 1-4. Their core mechanics were unchanged
// across the 2020-2025 statute snapshots inspected in 05 Part 8, so 2025 and
// 2026 share the list; each pack still carries its own complete copy.
func rulesOneToFour() []Rule {
	return []Rule{
		{1, "Classification precedes ACB", []cite.Code{cite.ClassCapital, cite.ClassBusinessExcluded}},
		{2, "ACB and gain/loss calculation", []cite.Code{cite.ACBAcquisitionCost, cite.GainDisposition}},
		{3, "Identical-property averaging", []cite.Code{cite.PoolAdd, cite.PoolAllocate, cite.IdentityTickerChange}},
		{4, "Superficial loss (two tests)", []cite.Code{
			cite.SLDenied, cite.SLACBAdd, cite.SLPartial, cite.SLRegisteredPermanent, cite.SLProvisional,
		}},
	}
}

func mustDate(s string) date.Date {
	d, err := date.Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func superficialWindow() (int, cite.Citation) {
	return 30, cite.Citation{
		Authority: `ITA 54 "superficial loss" (period beginning 30 days before and ending 30 days after the disposition)`,
		URL:       urlITA54,
		Kind:      cite.Statute,
	}
}

func pack2025() Pack {
	days, c := superficialWindow()
	return Pack{
		Key:                           Key{TaxYear: 2025, EffectiveFrom: mustDate("2025-01-01"), EffectiveTo: mustDate("2025-12-31")},
		Rules:                         rulesOneToFour(),
		SuperficialLossWindowDays:     days,
		SuperficialLossWindowCitation: c,
	}
}

func pack2026() Pack {
	days, c := superficialWindow()
	return Pack{
		Key:                           Key{TaxYear: 2026, EffectiveFrom: mustDate("2026-01-01"), EffectiveTo: mustDate("2026-12-31")},
		Rules:                         rulesOneToFour(),
		SuperficialLossWindowDays:     days,
		SuperficialLossWindowCitation: c,
	}
}
