package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*StatusSchedule)(nil)

// StatusScheduleFields holds the fields of a [StatusSchedule]. Create each
// value with its own constructor. A nil pointer leaves an optional field out.
type StatusScheduleFields struct {
	// PeriodBegin is period_begin, DateTime, required: "Begin of the
	// scheduled period."
	PeriodBegin DateTime
	// PeriodEnd is period_end, DateTime, optional: "End of the scheduled
	// period, if known."
	PeriodEnd *DateTime
	// Status is status, [Status], required: "Status value during the
	// scheduled period."
	Status Status
}

// StatusSchedule is the OCPI 2.3.0 class StatusSchedule: "This type is used to
// schedule status periods in the future."
//
// "The scheduled status is purely informational. When the status actually
// changes, the CPO must push an update to the EVSEs status field itself."
//
// Do not compare two StatusSchedule values with ==, because an optional field
// is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, StatusSchedule class.
type StatusSchedule struct {
	periodBegin DateTime
	periodEnd   *DateTime
	status      Status
}

// NewStatusSchedule creates a [StatusSchedule].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Status is empty.
//   - [ErrInvalidValue] if the spec does not list Status.
func NewStatusSchedule(fields StatusScheduleFields) (StatusSchedule, error) {
	err := checkEnum("status", fields.Status, ParseStatus)
	if err != nil {
		return StatusSchedule{}, err
	}

	return StatusSchedule{
		periodBegin: fields.PeriodBegin,
		periodEnd:   copyPointer(fields.PeriodEnd),
		status:      fields.Status,
	}, nil
}

// PeriodBegin returns the field period_begin.
func (s StatusSchedule) PeriodBegin() DateTime { return s.periodBegin }

// PeriodEnd returns a copy of the field period_end, or nil if it is absent.
func (s StatusSchedule) PeriodEnd() *DateTime {
	return copyPointer(s.periodEnd)
}

// Status returns the field status.
func (s StatusSchedule) Status() Status { return s.status }

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (s StatusSchedule) String() string {
	text := newClassText("StatusSchedule")
	text.add("period_begin", s.periodBegin)
	addOptional(text, "period_end", s.periodEnd)
	text.add("status", s.status)

	return text.String()
}
