package ocpi230types

import (
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Hours)(nil)

// HoursFields holds the fields of an [Hours]. Create each value with its own
// constructor.
type HoursFields struct {
	// Twentyfourseven is twentyfourseven, boolean, required: "True to
	// represent 24 hours a day and 7 days a week, except the given
	// exceptions."
	Twentyfourseven bool
	// RegularHours is regular_hours, items of type [RegularHours], a list
	// that can be empty: "Regular hours, weekday-based. Only to be used if
	// twentyfourseven=false, then this field needs to contain at least one
	// RegularHours object."
	RegularHours []RegularHours
	// ExceptionalOpenings is exceptional_openings, items of type
	// [ExceptionalPeriod], a list that can be empty: "Periods the station is
	// operating/accessible. Additional to regular_hours. May overlap regular
	// rules."
	ExceptionalOpenings []ExceptionalPeriod
	// ExceptionalClosings is exceptional_closings, items of type
	// [ExceptionalPeriod], a list that can be empty: "Periods the station is
	// not operating/accessible. Overwriting regular_hours and
	// exceptional_openings. Should not overlap exceptional_openings."
	ExceptionalClosings []ExceptionalPeriod
}

// Hours is the OCPI 2.3.0 class Hours: "Opening and access hours of the
// location."
//
// The spec says that the exceptional closings "should not overlap" the
// exceptional openings. The constructor does not check it.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Hours class.
type Hours struct {
	twentyfourseven     bool
	regularHours        []RegularHours
	exceptionalOpenings []ExceptionalPeriod
	exceptionalClosings []ExceptionalPeriod
}

// NewHours creates an [Hours].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrInvalidValue] if Twentyfourseven is true and RegularHours has items.
//   - [ErrEmptyValue] if Twentyfourseven is false and RegularHours is empty.
func NewHours(fields HoursFields) (Hours, error) {
	err := checkRegularHours(
		fields.Twentyfourseven, len(fields.RegularHours) != noItems,
	)
	if err != nil {
		return Hours{}, err
	}

	return Hours{
		twentyfourseven:     fields.Twentyfourseven,
		regularHours:        copyList(fields.RegularHours),
		exceptionalOpenings: copyList(fields.ExceptionalOpenings),
		exceptionalClosings: copyList(fields.ExceptionalClosings),
	}, nil
}

// checkRegularHours returns an error unless exactly one of the two is true.
func checkRegularHours(twentyfourseven, hasRegularHours bool) error {
	const section = "Locations, Hours"

	switch {
	case twentyfourseven && hasRegularHours:
		return inField("twentyfourseven", refused(
			"boolean", strconv.FormatBool(twentyfourseven),
			"regular_hours is only to be used if twentyfourseven=false",
			section,
		))
	case !twentyfourseven && !hasRegularHours:
		return inField("regular_hours", refused(
			"RegularHours", "",
			"if twentyfourseven=false, this field needs to contain at least "+
				"one RegularHours object",
			section,
		))
	default:
		return nil
	}
}

// Twentyfourseven returns the field twentyfourseven.
func (h Hours) Twentyfourseven() bool { return h.twentyfourseven }

// RegularHours returns a copy of the field regular_hours, or nil if the list
// is empty.
func (h Hours) RegularHours() []RegularHours { return copyList(h.regularHours) }

// ExceptionalOpenings returns a copy of the field exceptional_openings, or nil
// if the list is empty.
func (h Hours) ExceptionalOpenings() []ExceptionalPeriod {
	return copyList(h.exceptionalOpenings)
}

// ExceptionalClosings returns a copy of the field exceptional_closings, or nil
// if the list is empty.
func (h Hours) ExceptionalClosings() []ExceptionalPeriod {
	return copyList(h.exceptionalClosings)
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (h Hours) String() string {
	text := newClassText("Hours")
	text.addBool("twentyfourseven", h.twentyfourseven)
	text.addList("regular_hours", len(h.regularHours))
	text.addList("exceptional_openings", len(h.exceptionalOpenings))
	text.addList("exceptional_closings", len(h.exceptionalClosings))

	return text.String()
}
