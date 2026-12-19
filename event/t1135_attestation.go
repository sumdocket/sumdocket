package event

import "github.com/sumdocket/sumdocket/cite"

// AttestAccountLocation completes a missing original location. It is not a
// dated change of custody. WholeHistory must explicitly affirm that the
// attested fact applied throughout the account history in this journal.
type AttestAccountLocation struct {
	Account      AccountID
	Definition   Seq
	Location     AccountLocation
	WholeHistory bool
	Sourced
}

// Kind identifies an account location attestation.
func (AttestAccountLocation) Kind() Kind { return KindAttestAccountLocation }

// Validate checks the attestation fields before journal validation.
func (e AttestAccountLocation) Validate() error {
	if err := checkID("account", string(e.Account)); err != nil {
		return err
	}
	if e.Location != InCanada && e.Location != OutsideCanada {
		return cite.ErrInvalidEvent.New("attestation requires canada or foreign location")
	}
	return checkWholeHistory(e.Definition, e.WholeHistory, e.Source)
}

// SFPFact is a value-level attestation: zero is unstated, not false.
type SFPFact string

// SFPYes and SFPNo are explicit answers; an empty fact is invalid.
const (
	SFPYes SFPFact = "yes"
	SFPNo  SFPFact = "no"
)

// AttestSecuritySFP completes a missing original specified foreign property
// declaration. False is a valid explicit answer, not a default.
type AttestSecuritySFP struct {
	Security                 SecurityID
	Definition               Seq
	SpecifiedForeignProperty SFPFact
	WholeHistory             bool
	Sourced
}

// Kind identifies a specified foreign property attestation.
func (AttestSecuritySFP) Kind() Kind { return KindAttestSecuritySFP }

// Validate checks the attestation fields before journal validation.
func (e AttestSecuritySFP) Validate() error {
	if err := checkID("security", string(e.Security)); err != nil {
		return err
	}
	if e.SpecifiedForeignProperty != SFPYes && e.SpecifiedForeignProperty != SFPNo {
		return cite.ErrInvalidEvent.New("attestation requires an explicit specified_foreign_property value")
	}
	return checkWholeHistory(e.Definition, e.WholeHistory, e.Source)
}

func checkWholeHistory(seq Seq, whole bool, source Source) error {
	if seq <= 0 {
		return cite.ErrInvalidEvent.New("attestation requires the original definition sequence")
	}
	if !whole {
		return cite.ErrInvalidEvent.New("attestation requires explicit whole_history: true")
	}
	if !source.IsZero() {
		return cite.ErrInvalidEvent.New("attestation must be explicit, not an imported broker row")
	}
	return nil
}
