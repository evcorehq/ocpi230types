package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DayOfWeek("")

// DayOfWeek is the OCPI 2.3.0 enum DayOfWeek: a day on which a Tariff Element
// is active.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, DayOfWeek enum.
type DayOfWeek string

// The values of [DayOfWeek], as OCPI 2.3.0 Edition 2 lists them in Tariffs,
// DayOfWeek enum.
const (
	// DayOfWeekMonday is "MONDAY": "Monday".
	DayOfWeekMonday DayOfWeek = "MONDAY"
	// DayOfWeekTuesday is "TUESDAY": "Tuesday".
	DayOfWeekTuesday DayOfWeek = "TUESDAY"
	// DayOfWeekWednesday is "WEDNESDAY": "Wednesday".
	DayOfWeekWednesday DayOfWeek = "WEDNESDAY"
	// DayOfWeekThursday is "THURSDAY": "Thursday".
	DayOfWeekThursday DayOfWeek = "THURSDAY"
	// DayOfWeekFriday is "FRIDAY": "Friday".
	DayOfWeekFriday DayOfWeek = "FRIDAY"
	// DayOfWeekSaturday is "SATURDAY": "Saturday".
	DayOfWeekSaturday DayOfWeek = "SATURDAY"
	// DayOfWeekSunday is "SUNDAY": "Sunday".
	DayOfWeekSunday DayOfWeek = "SUNDAY"
)

// IsValid reports whether the spec lists the value.
func (d DayOfWeek) IsValid() bool {
	switch d {
	case DayOfWeekMonday, DayOfWeekTuesday, DayOfWeekWednesday,
		DayOfWeekThursday, DayOfWeekFriday, DayOfWeekSaturday,
		DayOfWeekSunday:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DayOfWeek) String() string { return string(d) }

// ParseDayOfWeek returns the [DayOfWeek] whose value is exactly input. The
// match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseDayOfWeek(input string) (DayOfWeek, error) {
	return parseEnum[DayOfWeek](
		input, "DayOfWeek", "Tariffs, DayOfWeek",
	)
}
