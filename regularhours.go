package ocpi230types

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*RegularHours)(nil)

// RegularHoursFields holds the fields of a [RegularHours]. Create each value
// with its own constructor.
type RegularHoursFields struct {
	// Weekday is weekday, int(1), required: "Number of day in the week, from
	// Monday (1) till Sunday (7)"
	Weekday int
	// PeriodBegin is period_begin, string(5), required: "Begin of the regular
	// period, in local time, given in hours and minutes. Must be in 24h
	// format with leading zeros. Example: "18:15"."
	PeriodBegin String5
	// PeriodEnd is period_end, string(5), required: "End of the regular
	// period, in local time, syntax as for period_begin. Must be later than
	// period_begin."
	PeriodEnd String5
}

// RegularHours is the OCPI 2.3.0 class RegularHours: "Regular recurring
// operation or access hours."
//
// The times are in the time zone of the Location.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, RegularHours class.
type RegularHours struct {
	weekday     int
	periodBegin String5
	periodEnd   String5
}

// NewRegularHours creates a [RegularHours].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrInvalidValue] if Weekday is not between 1 and 7.
//   - [ErrEmptyValue] or ErrInvalidValue if PeriodBegin or PeriodEnd is not a
//     time from 00:00 to 23:59. "#NA" is accepted, as in any string field.
//   - ErrInvalidValue if PeriodEnd is not later than PeriodBegin.
func NewRegularHours(fields RegularHoursFields) (RegularHours, error) {
	err := errors.Join(
		checkWeekday(fields.Weekday),
		checkPeriod(fields.PeriodBegin.Value(), fields.PeriodEnd.Value()),
	)
	if err != nil {
		return RegularHours{}, err
	}

	return RegularHours{
		weekday:     fields.Weekday,
		periodBegin: fields.PeriodBegin,
		periodEnd:   fields.PeriodEnd,
	}, nil
}

const (
	// monday and sunday are the first and the last weekday.
	monday = 1
	sunday = 7
	// regularHoursSection is the section that defines [RegularHours].
	regularHoursSection = "Locations, RegularHours"
	// periodType is the type of period_begin and period_end.
	periodType = "string(5)"
	// periodEnd is the spec name of the end of a period.
	periodEnd = "period_end"
)

// timeShape is the regular expression of the spec. "#NA" stands for a time that
// cannot be filled.
var timeShape = regexp.MustCompile(`^(([0-1][0-9]|2[0-3]):[0-5][0-9]|#NA)$`)

// checkWeekday returns an error if weekday is not a day of the week.
func checkWeekday(weekday int) error {
	if monday <= weekday && weekday <= sunday {
		return nil
	}

	return inField("weekday", refused(
		"int(1)", strconv.Itoa(weekday),
		"Number of day in the week, from Monday (1) till Sunday (7)",
		regularHoursSection,
	))
}

// checkPeriod checks the format of the two times, and then their order.
func checkPeriod(begin, end string) error {
	rule := textRule{
		typeName: periodType, section: regularHoursSection,
		rule: "the format must be ([0-1][0-9]|2[0-3]):[0-5][0-9]",
	}

	err := errors.Join(
		checkShape("period_begin", begin, timeShape, rule),
		checkShape(periodEnd, end, timeShape, rule),
	)
	if err != nil || begin == noData || end == noData || begin < end {
		return err
	}

	return inField(periodEnd, refused(
		periodType, end, "Must be later than period_begin",
		regularHoursSection,
	))
}

// Weekday returns the field weekday.
func (r RegularHours) Weekday() int { return r.weekday }

// PeriodBegin returns the field period_begin.
func (r RegularHours) PeriodBegin() String5 { return r.periodBegin }

// PeriodEnd returns the field period_end.
func (r RegularHours) PeriodEnd() String5 { return r.periodEnd }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (r RegularHours) String() string {
	text := newClassText("RegularHours")
	text.addInt("weekday", r.weekday)
	text.add("period_begin", r.periodBegin)
	text.add("period_end", r.periodEnd)

	return text.String()
}
