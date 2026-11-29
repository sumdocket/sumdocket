package cite

// Authority URLs, taken from 05 Tax Rule Inventory.
const (
	urlITA9    = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-9.html"
	urlITA39   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-39.html"
	urlITA40   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-40.html"
	urlITA47   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-47.html"
	urlITA53   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-53.html"
	urlITA54   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-54.html"
	urlT4037   = "https://www.canada.ca/en/revenue-agency/services/forms-publications/publications/t4037/capital-gains.html"
	urlIT387R2 = "https://www.canada.ca/en/revenue-agency/services/forms-publications/publications/it387r2-consolid/archived-meaning-identical-properties.html"
	urlIT456R  = "https://www.canada.ca/en/revenue-agency/services/forms-publications/publications/it456r/archived-capital-property-some-adjustments-cost-base.html"
	urlIT65    = "https://www.canada.ca/en/revenue-agency/services/forms-publications/publications/it65/archived-stock-splits-consolidations.html"
	urlITA38   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-38.html"
	urlITA111  = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-111.html"
	urlITA230  = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-230.html"
	urlFin2026 = "https://www.canada.ca/en/department-finance/services/publications/federal-tax-expenditures/2026/part-2.html"
	urlITA104  = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-104.html"
	urlMutual  = "https://www.canada.ca/en/revenue-agency/services/tax/individuals/topics/about-your-tax-return/tax-return/completing-a-tax-return/personal-income/line-12700-capital-gains/completing-schedule-3/tax-treatment-mutual-funds.html"
	urlITA261  = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-261.html"
	urlITA2333 = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-233.3.html"
	urlT1135QA = "https://www.canada.ca/en/revenue-agency/services/tax/international-non-residents/information-been-moved/foreign-reporting/questions-answers-about-form-t1135.html"
	urlACBCash = "https://www.adjustedcostbase.ca/blog/calculating-adjusted-cost-base-for-foreign-currency-cash/"
	urlACBFX   = "https://www.adjustedcostbase.ca/blog/calculating-adjusted-cost-base-with-foreign-currency-transactions/"
	urlITA51   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-51.html"
	urlITA851  = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-85.1.html"
	urlITA52   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-52.html"
	urlITA861s = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-86.1.html"
	urlITA85   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-85.html"
	urlITA86   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-86.html"
	urlITA87   = "https://laws-lois.justice.gc.ca/eng/acts/I-3.3/section-87.html"
	urlFolio   = "https://www.canada.ca/en/revenue-agency/services/tax/technical-information/income-tax/income-tax-folios-index/series-5-international-residency/series-5-international-residency-folio-4-foreign-currency/income-tax-folio-s5-f4-c1-income-tax-reporting-currency.html"
)

// Decision record paths (repo-relative).
const (
	dec0003 = "docs/decisions/0003-superficial-loss-proration.md"
	dec0004 = "docs/decisions/0004-as-of-date-and-provisional.md"
	dec0005 = "docs/decisions/0005-classification.md"
	dec0006 = "docs/decisions/0006-security-identity.md"
	dec0007 = "docs/decisions/0007-recognition-date-and-ordering.md"
	dec0008 = "docs/decisions/0008-superficial-loss-acb-addition-timing.md"
	dec0009 = "docs/decisions/0009-registered-repurchase-declaration.md"
	dec0011 = "docs/decisions/0011-commissions.md"
	dec0020 = "docs/decisions/0020-distributions.md"
	dec0021 = "docs/decisions/0021-fractional-cash.md"
	dec0022 = "docs/decisions/0022-loss-balances-and-opening-balances.md"
	dec0023 = "docs/decisions/0023-schedule-3-line-mapping.md"
	dec0024 = "docs/decisions/0024-foreign-exchange-rates.md"
	dec0031 = "docs/decisions/0031-rates-file-inputs.md"
	dec0032 = "docs/decisions/0032-rate-gap-limit.md"
	dec0033 = "docs/decisions/0033-foreign-amount-dates.md"
	dec0027 = "docs/decisions/0027-currency-conversion-cost.md"
	dec0028 = "docs/decisions/0028-currency-losses-and-rule-4.md"
	dec0034 = "docs/decisions/0034-foreign-cash-pools.md"
	dec0029 = "docs/decisions/0029-currency-200-exclusion.md"
	dec0036 = "docs/decisions/0036-schedule-3-currency.md"
	dec0030 = "docs/decisions/0030-t1135-flag.md"
	dec0038 = "docs/decisions/0038-t1135-inputs-and-scope.md"
	dec0043 = "docs/decisions/0043-integrated-conversion.md"
	dec0045 = "docs/decisions/0045-slip-entry.md"
	dec0046 = "docs/decisions/0046-corporate-action-events.md"
	dec0047 = "docs/decisions/0047-rollover-routes.md"
	dec0048 = "docs/decisions/0048-elected-transfer.md"
	dec0049 = "docs/decisions/0049-spin-offs.md"
)

// Reason codes for rules 1-4 (05 Tax Rule Inventory).
const (
	ClassCapital           Code = "R01.CLASS.CAPITAL"
	ClassBusinessExcluded  Code = "R01.CLASS.BUSINESS_EXCLUDED"
	ACBAcquisitionCost     Code = "R02.ACB.ACQUISITION_COST"
	GainDisposition        Code = "R02.GAIN.DISPOSITION"
	PoolAdd                Code = "R03.POOL.ADD"
	PoolAllocate           Code = "R03.POOL.ALLOCATE"
	IdentityTickerChange   Code = "R03.IDENTITY.TICKER_CHANGE"
	SLDenied               Code = "R04.SL.DENIED"
	SLACBAdd               Code = "R04.SL.ACB_ADD"
	SLPartial              Code = "R04.SL.PARTIAL"
	SLRegisteredPermanent  Code = "R04.SL.REGISTERED_PERMANENT"
	SLProvisional          Code = "R04.SL.PROVISIONAL"
	ROCReduce              Code = "R06.ROC.REDUCE"
	ROCExcessGain          Code = "R06.ROC.EXCESS_GAIN"
	ROCNegativeIncrease    Code = "R06.ROC.NEGATIVE_INCREASE"
	SlipBox42Matches       Code = "R06.SLIP.BOX42_MATCHES"
	SlipBox42Mismatch      Code = "R06.SLIP.BOX42_MISMATCH"
	SlipUnallocatable      Code = "R06.SLIP.UNALLOCATABLE"
	DistReinvested         Code = "R07.DIST.REINVESTED"
	ACBOpeningAttested     Code = "R02.ACB.OPENING_ATTESTED"
	SplitUnits             Code = "R08.SPLIT.UNITS_REPLACED"
	RolloverConversion     Code = "R09.ROLLOVER.CONVERSION"
	RolloverShareExchange  Code = "R09.ROLLOVER.SHARE_EXCHANGE"
	RolloverAmalgamation   Code = "R09.ROLLOVER.AMALGAMATION"
	RolloverReorganization Code = "R09.ROLLOVER.REORGANIZATION"
	RolloverFMVAllocation  Code = "R09.ROLLOVER.FMV_ALLOCATION"
	ElectedTransfer        Code = "R09.ELECTED.TRANSFER"
	ElectedAmountAdjusted  Code = "R09.ELECTED.AMOUNT_ADJUSTED"
	ExchangeTaxable        Code = "R09.EXCHANGE.TAXABLE"
	ExchangeElectionOut    Code = "R09.EXCHANGE.ELECTION_OUT"
	SpinOffElected         Code = "R10.SPINOFF.ELECTED"
	SpinOffNotElected      Code = "R10.SPINOFF.NOT_ELECTED"
	FractionDisposed       Code = "R08.FRACTION.CASH_IN_LIEU"
	FXTranslated           Code = "R11.FX.TRANSLATED"
	FXPrecedingDay         Code = "R11.FX.PRECEDING_DAY"
	FXROCDateLimitation    Code = "R11.FX.ROC_DATE_LIMITATION"
	FXIntegrated           Code = "R11.FX.INTEGRATED_CONVERSION"
	CashAcquired           Code = "R11.CASH.ACQUIRED"
	CashDisposed           Code = "R11.CASH.DISPOSED"
	CashActualCAD          Code = "R11.CASH.ACTUAL_CAD"
	CashGain               Code = "R11.CASH.GAIN"
	CashLoss               Code = "R11.CASH.LOSS"
	CashRule4NotApplied    Code = "R11.CASH.RULE4_NOT_APPLIED"
	CashTransfer           Code = "R11.CASH.TRANSFER"
	CurrencyExclusion      Code = "R11.EXCLUSION.APPLIED"
	T1135Required          Code = "R13.T1135.REQUIRED"
	T1135NotRequired       Code = "R13.T1135.NOT_REQUIRED"
	T1135PartBRequired     Code = "R13.T1135.PART_B_REQUIRED"
	InclusionRate          Code = "R12.INCLUSION.RATE"
	LossCarryover          Code = "R19.LOSS.CARRYOVER"
	ReportDispositions     Code = "R20.REPORT.DISPOSITIONS"
	ReportT3Gains          Code = "R20.REPORT.T3_CAPITAL_GAINS"
)

var (
	citeITA9      = Citation{"ITA 9", urlITA9, Statute}
	citeITA39     = Citation{"ITA 39(1)", urlITA39, Statute}
	citeITA40     = Citation{"ITA 40(1)(a)-(b)", urlITA40, Statute}
	citeITA40g    = Citation{"ITA 40(2)(g)(i)", urlITA40, Statute}
	citeITA47     = Citation{"ITA 47(1)", urlITA47, Statute}
	citeITA53     = Citation{"ITA 53", urlITA53, Statute}
	citeITA53f    = Citation{"ITA 53(1)(f)", urlITA53, Statute}
	citeITA54ACB  = Citation{`ITA 54 "adjusted cost base"`, urlITA54, Statute}
	citeITA54SL   = Citation{`ITA 54 "superficial loss"`, urlITA54, Statute}
	citeT4037     = Citation{"CRA T4037 Capital Gains", urlT4037, Guide}
	citeIT387R2   = Citation{"CRA IT-387R2 paras 1-3 (archived)", urlIT387R2, Administrative}
	citeIT456R12  = Citation{"CRA IT-456R para 12 (archived; administrative practice, not statute)", urlIT456R, Administrative}
	citeITA39Full = Citation{"ITA 39(1), 39(4)-(6)", urlITA39, Statute}
	citeITA53ROC  = Citation{"ITA 53(2)(h)(i.1) (trust units), 53(2)(a)(ii) (corporate capital reductions)", urlITA53, Statute}
	citeITA40_3   = Citation{"ITA 40(3), 53(1)(a)", urlITA40, Statute}
	citeMutual    = Citation{`CRA "Tax treatment of mutual funds" (Schedule 3 guidance)`, urlMutual, Guide}
	citeITA104    = Citation{"ITA 104(13), 104(21)", urlITA104, Statute}
	citeIT65      = Citation{"CRA IT-65 Stock Splits and Consolidations (archived)", urlIT65, Administrative}
	citeITA38     = Citation{"ITA 38(a)-(b)", urlITA38, Statute}
	citeFin2026   = Citation{"Department of Finance, Report on Federal Tax Expenditures 2026, Part 2", urlFin2026, Guide}
	citeITA111    = Citation{"ITA 111", urlITA111, Statute}
	citeITA230    = Citation{"ITA 40(1), 230", urlITA230, Statute}
	citeITA261    = Citation{"ITA 261(1), 261(2)", urlITA261, Statute}
	citeFolioRate = Citation{"CRA Folio S5-F4-C1 paras 1.3-1.8", urlFolio, Administrative}
	citeFolio14   = Citation{"CRA Folio S5-F4-C1 para 1.4", urlFolio, Administrative}
	citeFolioDay  = Citation{"CRA Folio S5-F4-C1 paras 1.3, 1.8 (the day the amount arises)", urlFolio, Administrative}
	citeITA39_2   = Citation{"ITA 39(2)", urlITA39, Statute}
	citeITA39_11  = Citation{"ITA 39(1.1)", urlITA39, Statute}
	citeITA2333   = Citation{`ITA 233.3(1) "specified foreign property", 233.3(3)`, urlITA2333, Statute}
	citeITA261_1  = Citation{`ITA 261(1) "relevant spot rate" (a rate "acceptable to the Minister")`, urlITA261, Statute}
	citeFolioAlt  = Citation{"CRA Folio S5-F4-C1 paras 1.4-1.6 (alternative rates)", urlFolio, Administrative}
	citeACBCash   = Citation{"AdjustedCostBase.ca, author reply of 2 Apr 2024 (commentary, not CRA)", urlACBCash, Secondary}
	citeACBFX     = Citation{"AdjustedCostBase.ca, author replies of 5 Oct 2015, 21 Mar 2016, 22 Jan 2018 (commentary, not CRA)", urlACBFX, Secondary}
	citeITA51     = Citation{"ITA 51(1)(c)-(d)", urlITA51, Statute}
	citeITA851    = Citation{"ITA 85.1(1)(a), 85.1(2)", urlITA851, Statute}
	citeITA8515   = Citation{"ITA 85.1(5)-(6)", urlITA851, Statute}
	citeITA85a    = Citation{"ITA 85(1)(a)-(c.1), (e.3)", urlITA85, Statute}
	citeITA85f    = Citation{"ITA 85(1)(f)-(h)", urlITA85, Statute}
	citeITA851eo  = Citation{"ITA 85.1(1) (the vendor includes the gain or loss in income)", urlITA851, Statute}
	citeITA861s   = Citation{"ITA 86.1(1)-(3)", urlITA861s, Statute}
	citeITA52_2   = Citation{"ITA 52(2)", urlITA52, Statute}
	citeITA861b   = Citation{"ITA 86.1(1)(b), 86.1(2)(f)", urlITA861s, Statute}
	citeITA861    = Citation{"ITA 86(1)(a)-(c)", urlITA86, Statute}
	citeITA874    = Citation{"ITA 87(4)", urlITA87, Statute}
	citeT1135QA   = Citation{"CRA Questions and answers about Form T1135", urlT1135QA, Administrative}
)

var reasons = func() map[Code]Reason {
	list := []Reason{
		{
			Code:      ClassCapital,
			Summary:   "Event classified as capital by user input; included in the capital ledger.",
			Citations: []Citation{citeITA39Full},
			Decisions: []string{dec0005},
		},
		{
			Code:      ClassBusinessExcluded,
			Summary:   "Event classified as business/trading by user input; excluded from the capital ledger.",
			Citations: []Citation{citeITA9, citeITA39},
			Decisions: []string{dec0005},
		},
		{
			Code:      ACBAcquisitionCost,
			Summary:   "Cost of acquisition, including acquisition expenses (commission), added to ACB.",
			Citations: []Citation{citeITA54ACB, citeITA53, citeT4037},
			Decisions: []string{dec0011},
		},
		{
			Code:      GainDisposition,
			Summary:   "Capital gain or loss: proceeds of disposition minus allocated ACB minus outlays and expenses of disposition.",
			Citations: []Citation{citeITA40, citeT4037},
			Decisions: []string{dec0011},
		},
		{
			Code:      PoolAdd,
			Summary:   "Acquisition averaged into the identical-property pool of the same taxpayer.",
			Citations: []Citation{citeITA47, citeIT387R2},
			Decisions: []string{dec0006},
		},
		{
			Code:      PoolAllocate,
			Summary:   "Disposition takes the average-cost share of the pool's ACB; average unit cost is unchanged.",
			Citations: []Citation{citeITA47, citeIT387R2},
			Decisions: []string{dec0006},
		},
		{
			Code:      IdentityTickerChange,
			Summary:   "Ticker label changed; security identity and pool unchanged.",
			Citations: []Citation{citeITA47, citeIT387R2},
			Decisions: []string{dec0006},
		},
		{
			Code:      SLDenied,
			Summary:   "Loss (or part of it) denied as a superficial loss.",
			Citations: []Citation{citeITA54SL, citeITA40g},
			Decisions: []string{dec0003, dec0007},
		},
		{
			Code:      SLACBAdd,
			Summary:   "Denied superficial loss added to the ACB of the substituted property.",
			Citations: []Citation{citeITA53f},
			Decisions: []string{dec0003, dec0008},
		},
		{
			Code:      SLPartial,
			Summary:   "Superficial loss prorated over units reacquired and held at window end (administrative practice, not statute).",
			Citations: []Citation{citeIT456R12},
			Decisions: []string{dec0003},
		},
		{
			Code:      SLRegisteredPermanent,
			Summary:   "Denied loss attributable to a registered-plan repurchase; permanently denied, no taxable ACB addition.",
			Citations: []Citation{citeITA54SL, citeITA40g},
			Decisions: []string{dec0009},
		},
		{
			Code:      ROCReduce,
			Summary:   "Return of capital (per unit x units held on the record date) reduces ACB, never below zero.",
			Citations: []Citation{citeITA53ROC, citeMutual},
			Decisions: []string{dec0020},
		},
		{
			Code:      ROCExcessGain,
			Summary:   "Return of capital in excess of ACB is an immediate capital gain; ACB is reset to zero.",
			Citations: []Citation{citeITA40_3, citeITA54ACB},
			Decisions: []string{dec0020},
		},
		{
			Code:      ROCNegativeIncrease,
			Summary:   "A negative return of capital (negative T3 box 42) increases ACB by its magnitude.",
			Citations: []Citation{citeMutual},
			Decisions: []string{dec0020},
		},
		{
			Code:      SlipBox42Matches,
			Summary:   "T3 box 42 equals the year's return-of-capital adjustments to this taxpayer's pool of the security; the slip changes nothing.",
			Citations: []Citation{citeITA53ROC, citeMutual},
			Decisions: []string{dec0045},
		},
		{
			Code: SlipBox42Mismatch,
			Summary: "T3 box 42 differs from the year's return-of-capital adjustments to this taxpayer's pool of the security. " +
				"Nothing is adjusted: check the issuer's per-unit breakdown and enter or correct return_of_capital events.",
			Citations: []Citation{citeITA53ROC, citeMutual},
			Decisions: []string{dec0045},
		},
		{
			Code:      SlipUnallocatable,
			Summary:   "A T3 box 42 amount not tied to exactly one security cannot be allocated among securities or record dates; nothing is adjusted.",
			Citations: []Citation{citeITA53ROC, citeMutual},
			Decisions: []string{dec0020, dec0045},
		},
		{
			Code:      DistReinvested,
			Summary:   "Reinvested distribution: the actual reinvestment cost and units are added to the pool; the distribution itself is income, reported separately.",
			Citations: []Citation{citeITA104, citeITA47},
			Decisions: []string{dec0020},
		},
		{
			Code:      ACBOpeningAttested,
			Summary:   "Opening position carried in with units and ACB attested by the user (not unverified broker book value).",
			Citations: []Citation{citeITA54ACB, citeITA53},
			Decisions: []string{dec0022},
		},
		{
			Code:      SplitUnits,
			Summary:   "Split or consolidation: every unit is replaced proportionally; total ACB is unchanged and nothing is acquired.",
			Citations: []Citation{citeIT65},
		},
		{
			Code:      RolloverConversion,
			Summary:   "Convertible property exchanged for shares of the same corporation: not a disposition; its ACB becomes the cost of the shares received.",
			Citations: []Citation{citeITA51},
			Decisions: []string{dec0046, dec0047},
		},
		{
			Code:      RolloverShareExchange,
			Summary:   "Share-for-share exchange: the old shares are deemed disposed of at their ACB (no gain) and the shares received cost that ACB.",
			Citations: []Citation{citeITA851, citeITA8515},
			Decisions: []string{dec0046, dec0047},
		},
		{
			Code:      RolloverAmalgamation,
			Summary:   "Amalgamation: the old shares are deemed disposed of at their ACB (no gain) and the new corporation's shares cost that ACB.",
			Citations: []Citation{citeITA874},
			Decisions: []string{dec0046, dec0047},
		},
		{
			Code:      RolloverReorganization,
			Summary:   "Reorganization of capital: the shares received cost the old ACB less the non-share consideration (not below zero); proceeds are that cost plus the non-share consideration, so a gain arises only where it exceeds the ACB.",
			Citations: []Citation{citeITA861},
			Decisions: []string{dec0046, dec0047},
		},
		{
			Code:      RolloverFMVAllocation,
			Summary:   "Cost of the shares received split among their classes by relative FMV immediately after the exchange (or the issuer's allocation percentages).",
			Citations: []Citation{citeITA51, citeITA861, citeITA874},
			Decisions: []string{dec0046},
		},
		{
			Code:      ElectedTransfer,
			Summary:   "Transfer to a corporation under a joint 85(1) election: proceeds are the elected amount; the consideration costs its share of it, boot first, then preferred shares up to their FMV, then common shares.",
			Citations: []Citation{citeITA85a, citeITA85f},
			Decisions: []string{dec0046, dec0048},
		},
		{
			Code:      ElectedAmountAdjusted,
			Summary:   "The elected amount was outside the statutory limits and is deemed to be the limit instead: no more than the property's FMV, no less than the lesser of FMV and cost amount, and no less than the boot's FMV.",
			Citations: []Citation{citeITA85a},
			Decisions: []string{dec0048},
		},
		{
			Code:      ExchangeTaxable,
			Summary:   "Exchange no rollover applies to: a disposition at the FMV of everything received, which then costs its FMV.",
			Citations: []Citation{citeITA40, citeT4037},
			Decisions: []string{dec0046, dec0047},
		},
		{
			Code:      ExchangeElectionOut,
			Summary:   "The taxpayer reports the share-for-share exchange instead of rolling it over: a disposition at the FMV of the shares received, which then cost their FMV.",
			Citations: []Citation{citeITA851eo, citeITA40},
			Decisions: []string{dec0047},
		},
		{
			Code:      SpinOffElected,
			Summary:   "Eligible foreign spin-off with the taxpayer's 86.1 election: not income; the original shares' ACB is reduced by its FMV share for the spin-off shares, which cost that reduction.",
			Citations: []Citation{citeITA861s},
			Decisions: []string{dec0046, dec0049},
		},
		{
			Code:      SpinOffNotElected,
			Summary:   "Spin-off without the 86.1 election: the shares received cost their FMV and the original ACB is unchanged; their FMV is a dividend in kind, income reported outside the capital ledger.",
			Citations: []Citation{citeITA52_2, citeITA861b},
			Decisions: []string{dec0046, dec0049},
		},
		{
			Code:      FractionDisposed,
			Summary:   "Cash in lieu of a fractional unit: an ordinary disposition of exactly the fraction, with ACB allocated pro rata.",
			Citations: []Citation{citeIT65},
			Decisions: []string{dec0021},
		},
		{
			Code:      FXTranslated,
			Summary:   "Foreign-currency amount translated to Canadian dollars at the Bank of Canada rate for its own date, used exactly as published.",
			Citations: []Citation{citeITA261, citeFolioRate, citeT4037},
			Decisions: []string{dec0024, dec0031, dec0033},
		},
		{
			Code:      FXPrecedingDay,
			Summary:   "No Bank of Canada rate was published on the amount's date; the rate of the closest preceding quoted day is used.",
			Citations: []Citation{citeFolio14},
			Decisions: []string{dec0024, dec0032},
		},
		{
			Code:      FXROCDateLimitation,
			Summary:   "Known limitation: no authority fixes the date for translating a return of capital; the payment date is used by analogy with dividends.",
			Citations: []Citation{citeFolioDay},
			Decisions: []string{dec0033},
		},
		{
			Code: FXIntegrated,
			Summary: "Security priced in a foreign currency, traded in Canadian dollars: the CAD actually paid or received, " +
				"including the broker's conversion spread and fees once, is the cost or proceeds; no exchange rate is applied. " +
				"Direct support is non-CRA commentary; official sources are consistent but silent on an embedded spread. " +
				"Pending confirmation by a Canadian tax specialist.",
			Citations: []Citation{citeITA261_1, citeFolioAlt, citeT4037, citeACBCash, citeACBFX},
			Decisions: []string{dec0043},
		},
		{
			Code:      CashAcquired,
			Summary:   "Foreign currency acquired; its CAD cost is averaged into the taxpayer's pool for that currency, across their accounts.",
			Citations: []Citation{citeITA47, citeITA261},
			Decisions: []string{dec0034},
		},
		{
			Code:      CashDisposed,
			Summary:   "Foreign currency disposed of (spent on a purchase, converted or paid out); proceeds are its CAD value, and the pool's average cost is allocated.",
			Citations: []Citation{citeITA39_2, citeITA47, citeITA261},
			Decisions: []string{dec0034},
		},
		{
			Code:      CashActualCAD,
			Summary:   "Conversion to or from Canadian dollars: the CAD actually paid or received is the currency's cost or proceeds; no exchange rate is used.",
			Citations: []Citation{citeITA54ACB, citeITA261},
			Decisions: []string{dec0027},
		},
		{
			Code:      CashGain,
			Summary:   "Capital gain on foreign currency, reported net of the year's other currency gains and losses after the $200 exclusion.",
			Citations: []Citation{citeITA39_2, citeITA39_11, citeT4037},
			Decisions: []string{dec0034},
		},
		{
			Code:      CashLoss,
			Summary:   "Capital loss on foreign currency, reported net of the year's other currency gains and losses after the $200 exclusion.",
			Citations: []Citation{citeITA39_2, citeITA39_11, citeT4037},
			Decisions: []string{dec0034},
		},
		{
			Code:      CashRule4NotApplied,
			Summary:   "Known limitation: the superficial-loss rule is not applied to a currency loss; CRA's interpretations on cash and the stop-loss rules are not consistent.",
			Citations: []Citation{citeITA54SL},
			Decisions: []string{dec0028},
		},
		{
			Code:      CashTransfer,
			Summary:   "Transfer between the taxpayer's own accounts: not a disposition, so no gain, no loss and no exchange rate.",
			Citations: []Citation{citeITA39_2},
			Decisions: []string{dec0034},
		},
		{
			Code:      CurrencyExclusion,
			Summary:   "An individual's foreign currency gains and losses for the year are netted, and only the part of the net beyond $200 either way is reported; on the 2025 Schedule 3 it goes on line 6 with the year's total currency proceeds.",
			Citations: []Citation{citeITA39_11, citeT4037},
			Decisions: []string{dec0029, dec0036},
		},
		{
			Code:      T1135Required,
			Summary:   "The cost amount of specified foreign property was more than $100,000 at some time in the year (cost, not market value), so Form T1135 must be filed.",
			Citations: []Citation{citeITA2333, citeT1135QA},
			Decisions: []string{dec0030, dec0038},
		},
		{
			Code:      T1135NotRequired,
			Summary:   "The cost amount of specified foreign property never exceeded $100,000 in the year, so Form T1135 is not required; exactly $100,000 does not trigger it.",
			Citations: []Citation{citeITA2333, citeT1135QA},
			Decisions: []string{dec0030, dec0038},
		},
		{
			Code:      T1135PartBRequired,
			Summary:   "The cost amount reached $250,000 at some time in the year, so the detailed Part B of Form T1135 is required; below that the taxpayer may choose Part A or Part B.",
			Citations: []Citation{citeT1135QA},
			Decisions: []string{dec0030},
		},
		{
			Code:      InclusionRate,
			Summary:   "Taxable capital gain and net capital loss use the tax year's inclusion rate (one-half for 2025 and 2026).",
			Citations: []Citation{citeITA38, citeFin2026},
		},
		{
			Code:      LossCarryover,
			Summary:   "Net capital losses carry back three years and forward indefinitely; balances are reported, not applied (the taxpayer elects on the return).",
			Citations: []Citation{citeITA111},
			Decisions: []string{dec0022},
		},
		{
			Code:      ReportDispositions,
			Summary:   "Every actual and deemed disposition is reported, including losses and those producing no tax, with the Schedule 3 line mapping of the year.",
			Citations: []Citation{citeITA230, citeT4037},
			Decisions: []string{dec0023},
		},
		{
			Code: ReportT3Gains,
			Summary: "Capital gains (or losses) from T3 slips (box 21) are reported on their own Schedule 3 line, " +
				"separately from gains on selling units, and are never added to ACB.",
			Citations: []Citation{citeITA230, citeT4037},
			Decisions: []string{dec0045},
		},
		{
			Code:      SLProvisional,
			Summary:   "Superficial-loss window still open at the as-of date; result is provisional.",
			Citations: []Citation{citeITA54SL},
			Decisions: []string{dec0004},
		},
	}
	m := make(map[Code]Reason, len(list))
	for _, r := range list {
		if _, dup := m[r.Code]; dup {
			panic("cite: duplicate reason code " + string(r.Code))
		}
		m[r.Code] = r
	}
	return m
}()
