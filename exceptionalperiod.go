package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ExceptionalPeriod)(nil)

// ExceptionalPeriodFields holds the fields of an [ExceptionalPeriod]. Create
// each value with its own constructor.
type ExceptionalPeriodFields struct {
	// PeriodBegin is period_begin, DateTime, required: "Begin of the
	// exception. In UTC, time_zone field can be used to convert to local
	// time."
	PeriodBegin DateTime
	// PeriodEnd is period_end, DateTime, required: "End of the exception. In
	// UTC, time_zone field can be used to convert to local time."
	PeriodEnd DateTime
}

// ExceptionalPeriod is the OCPI 2.3.0 class ExceptionalPeriod: "Specifies one
// exceptional period for opening or access hours."
//
// The spec does not say that the end must be later than the begin, so the
// constructor does not check it.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, ExceptionalPeriod class.
type ExceptionalPeriod struct {
	periodBegin DateTime
	periodEnd   DateTime
}

// NewExceptionalPeriod creates an [ExceptionalPeriod]. The spec states no rule
// between the fields, so the error is always nil.
func NewExceptionalPeriod(
	fields ExceptionalPeriodFields,
) (ExceptionalPeriod, error) {
	return ExceptionalPeriod{
		periodBegin: fields.PeriodBegin,
		periodEnd:   fields.PeriodEnd,
	}, nil
}

// PeriodBegin returns the field period_begin.
func (e ExceptionalPeriod) PeriodBegin() DateTime { return e.periodBegin }

// PeriodEnd returns the field period_end.
func (e ExceptionalPeriod) PeriodEnd() DateTime { return e.periodEnd }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (e ExceptionalPeriod) String() string {
	text := newClassText("ExceptionalPeriod")
	text.add("period_begin", e.periodBegin)
	text.add("period_end", e.periodEnd)

	return text.String()
}
