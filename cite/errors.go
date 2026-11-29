package cite

import (
	"errors"
	"fmt"
)

// ErrorCode identifies an engine refusal: E.<AREA>.<NAME> (decision 0016).
type ErrorCode string

// Engine error codes. The engine refuses to guess: each of these stops the
// calculation with no partial output.
const (
	ErrInvalidEvent          ErrorCode = "E.EVENT.INVALID"
	ErrUnsupportedEvent      ErrorCode = "E.SCOPE.UNSUPPORTED_EVENT"
	ErrMissingClassification ErrorCode = "E.R01.MISSING_CLASSIFICATION"
	ErrClassificationChange  ErrorCode = "E.R01.CLASSIFICATION_CHANGE"
	ErrInsufficientUnits     ErrorCode = "E.R03.INSUFFICIENT_UNITS"
	ErrUnknownSecurity       ErrorCode = "E.R03.UNKNOWN_SECURITY"
	ErrDeclarationMissing    ErrorCode = "E.R04.DECLARATION_MISSING"
	ErrOverlappingWindows    ErrorCode = "E.R04.OVERLAPPING_WINDOWS"
	ErrMixedClassification   ErrorCode = "E.R04.MIXED_CLASSIFICATION"
	ErrNoHolding             ErrorCode = "E.R06.NO_HOLDING"
	ErrOpeningNotFirst       ErrorCode = "E.R03.OPENING_NOT_FIRST"
	ErrNoFraction            ErrorCode = "E.R08.NO_FRACTION"
	ErrMultipleAccounts      ErrorCode = "E.R08.MULTIPLE_ACCOUNTS"
	ErrSplitNoHolding        ErrorCode = "E.R08.NO_HOLDING"
	ErrReorgNoHolding        ErrorCode = "E.R09.NO_HOLDING"
	ErrReorgClassification   ErrorCode = "E.R09.CLASSIFICATION_MISMATCH"
	ErrLossElection          ErrorCode = "E.R09.LOSS_ELECTION"
	ErrSpinOffNoHolding      ErrorCode = "E.R10.NO_HOLDING"
	ErrFMVRequired           ErrorCode = "E.R09.FMV_REQUIRED"
	ErrSubstitutedProperty   ErrorCode = "E.R04.SUBSTITUTED_PROPERTY"
	ErrRatesFileInvalid      ErrorCode = "E.R11.RATES_FILE_INVALID"
	ErrRateNotCovered        ErrorCode = "E.R11.RATE_NOT_COVERED"
	ErrSeriesMissing         ErrorCode = "E.R11.SERIES_MISSING"
	ErrRateConflict          ErrorCode = "E.R11.RATE_CONFLICT"
	ErrRateGap               ErrorCode = "E.R11.RATE_GAP"
	ErrInsufficientCash      ErrorCode = "E.R11.INSUFFICIENT_CASH"
	ErrBusinessForeignCash   ErrorCode = "E.R11.BUSINESS_FOREIGN_CASH"
	ErrSFPUndeclared         ErrorCode = "E.R13.SFP_UNDECLARED"
	ErrLocationUndeclared    ErrorCode = "E.R13.LOCATION_UNDECLARED"
	ErrBusinessProperty      ErrorCode = "E.R13.BUSINESS_PROPERTY"
	ErrAccountOverdrawn      ErrorCode = "E.R13.ACCOUNT_OVERDRAWN"
	ErrSchedule3Unverified   ErrorCode = "E.R20.SCHEDULE3_UNVERIFIED"
	ErrPackNotFound          ErrorCode = "E.PACK.NOT_FOUND"
	ErrBadReference          ErrorCode = "E.JOURNAL.BAD_REFERENCE"
	ErrAsOfRequired          ErrorCode = "E.INPUT.AS_OF_REQUIRED"
)

var errorCodes = []ErrorCode{
	ErrInvalidEvent,
	ErrUnsupportedEvent,
	ErrMissingClassification,
	ErrClassificationChange,
	ErrInsufficientUnits,
	ErrUnknownSecurity,
	ErrDeclarationMissing,
	ErrOverlappingWindows,
	ErrMixedClassification,
	ErrNoHolding,
	ErrOpeningNotFirst,
	ErrNoFraction,
	ErrMultipleAccounts,
	ErrSplitNoHolding,
	ErrReorgNoHolding,
	ErrReorgClassification,
	ErrLossElection,
	ErrSpinOffNoHolding,
	ErrFMVRequired,
	ErrSubstitutedProperty,
	ErrRatesFileInvalid,
	ErrRateNotCovered,
	ErrSeriesMissing,
	ErrRateConflict,
	ErrRateGap,
	ErrInsufficientCash,
	ErrBusinessForeignCash,
	ErrSFPUndeclared,
	ErrLocationUndeclared,
	ErrBusinessProperty,
	ErrAccountOverdrawn,
	ErrSchedule3Unverified,
	ErrPackNotFound,
	ErrBadReference,
	ErrAsOfRequired,
}

// AllErrorCodes returns every registered error code.
func AllErrorCodes() []ErrorCode {
	return append([]ErrorCode(nil), errorCodes...)
}

func (c ErrorCode) registered() bool {
	for _, k := range errorCodes {
		if k == c {
			return true
		}
	}
	return false
}

// Error is an engine refusal carrying its code.
type Error struct {
	Code   ErrorCode
	Detail string
}

// New returns an *Error with code c. It panics if c is not registered,
// because that is a programming error, not a user input error.
func (c ErrorCode) New(detail string) *Error {
	if !c.registered() {
		panic("cite: unregistered error code " + string(c))
	}
	return &Error{Code: c, Detail: detail}
}

// Newf is New with fmt.Sprintf formatting.
func (c ErrorCode) Newf(format string, args ...any) *Error {
	return c.New(fmt.Sprintf(format, args...))
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return string(e.Code)
	}
	return string(e.Code) + ": " + e.Detail
}

// IsCode reports whether err is or wraps an *Error with code c.
func IsCode(err error, c ErrorCode) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == c
}
