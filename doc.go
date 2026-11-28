// Package sumdocket is a deterministic Canadian adjusted cost base (ACB) and
// capital gains engine.
//
// All state is a pure function of an append-only journal of user events and a
// rule pack for the relevant tax year. Every computed number carries a reason
// code and a citation to the statute or CRA source it implements. Missing or
// ambiguous input produces an explicit error, never an estimate.
//
// Engine behaviour choices are recorded in docs/decisions.
package sumdocket
