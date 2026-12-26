package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfile)(nil)

// ChargingProfileFields holds the fields of a [ChargingProfile]. Create each
// value with its own constructor. A nil pointer leaves an optional field out.
type ChargingProfileFields struct {
	// StartDateTime is start_date_time, DateTime, optional: "Starting point
	// of an absolute profile. If absent the profile will be relative to start
	// of charging."
	StartDateTime *DateTime
	// Duration is duration, int, optional: "Duration of the charging profile
	// in seconds. If the duration is left empty, the last period will
	// continue indefinitely or until end of the transaction in case
	// start_date_time is absent."
	Duration *int
	// ChargingRateUnit is charging_rate_unit, [ChargingRateUnit], required:
	// "The unit of measure."
	ChargingRateUnit ChargingRateUnit
	// MinChargingRate is min_charging_rate, number, optional: "Minimum
	// charging rate supported by the EV. Accepts at most one digit fraction
	// (e.g. 8.1)"
	MinChargingRate *Number
	// ChargingProfilePeriod is charging_profile_period, items of type
	// [ChargingProfilePeriod], a list that can be empty: "List of
	// ChargingProfilePeriod elements defining maximum power or current usage
	// over time."
	ChargingProfilePeriod []ChargingProfilePeriod
}

// ChargingProfile is the OCPI 2.3.0 class ChargingProfile: "Charging profile
// class defines a list of charging periods."
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ChargingProfile class.
type ChargingProfile struct {
	startDateTime         *DateTime
	duration              *int
	chargingRateUnit      ChargingRateUnit
	minChargingRate       *Number
	chargingProfilePeriod []ChargingProfilePeriod
}

// NewChargingProfile creates a [ChargingProfile].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if ChargingRateUnit is empty.
//   - [ErrInvalidValue] if the spec does not list ChargingRateUnit.
//   - ErrInvalidValue if MinChargingRate has more than one decimal.
func NewChargingProfile(fields ChargingProfileFields) (ChargingProfile, error) {
	err := errors.Join(
		checkEnum(
			"charging_rate_unit", fields.ChargingRateUnit,
			ParseChargingRateUnit,
		),
		checkOneDecimal("min_charging_rate", fields.MinChargingRate),
	)
	if err != nil {
		return ChargingProfile{}, err
	}

	return ChargingProfile{
		startDateTime:         copyPointer(fields.StartDateTime),
		duration:              copyPointer(fields.Duration),
		chargingRateUnit:      fields.ChargingRateUnit,
		minChargingRate:       copyPointer(fields.MinChargingRate),
		chargingProfilePeriod: copyList(fields.ChargingProfilePeriod),
	}, nil
}

// StartDateTime returns a copy of the field start_date_time, or nil if it is
// absent.
func (c ChargingProfile) StartDateTime() *DateTime {
	return copyPointer(c.startDateTime)
}

// Duration returns a copy of the field duration, or nil if it is absent.
func (c ChargingProfile) Duration() *int { return copyPointer(c.duration) }

// ChargingRateUnit returns the field charging_rate_unit.
func (c ChargingProfile) ChargingRateUnit() ChargingRateUnit {
	return c.chargingRateUnit
}

// MinChargingRate returns a copy of the field min_charging_rate, or nil if it
// is absent.
func (c ChargingProfile) MinChargingRate() *Number {
	return copyPointer(c.minChargingRate)
}

// ChargingProfilePeriod returns a copy of the field charging_profile_period,
// or nil if the list is empty.
func (c ChargingProfile) ChargingProfilePeriod() []ChargingProfilePeriod {
	return copyList(c.chargingProfilePeriod)
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (c ChargingProfile) String() string {
	text := newClassText("ChargingProfile")
	addOptional(text, "start_date_time", c.startDateTime)
	text.addOptionalInt("duration", c.duration)
	text.add("charging_rate_unit", c.chargingRateUnit)
	addOptional(text, "min_charging_rate", c.minChargingRate)
	text.addList("charging_profile_period", len(c.chargingProfilePeriod))

	return text.String()
}
