package ocpi230types

import (
	"errors"
	"fmt"
	"regexp"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffRestrictions)(nil)

// TariffRestrictionsFields holds the fields of a [TariffRestrictions]. Create
// each value with its own constructor. A nil pointer leaves an optional field
// out.
type TariffRestrictionsFields struct {
	// StartTime is start_time, string(5), optional: "Start time of day in
	// local time, for example 13:30, valid from this time of the day."
	StartTime *String5
	// EndTime is end_time, string(5), optional: "End time of day in local
	// time, for example 19:45, valid until this time of the day. If end_time
	// < start_time then the period wraps around to the next day. To stop at
	// end of the day use: 00:00."
	EndTime *String5
	// StartDate is start_date, string(10), optional: "Start date in local
	// time, for example: 2015-12-24, valid from this day (inclusive)."
	StartDate *String10
	// EndDate is end_date, string(10), optional: "End date in local time, for
	// example: 2015-12-27, valid until this day (exclusive)."
	EndDate *String10
	// MinKwh is min_kwh, number, optional: "Minimum consumed energy in kWh,
	// for example 20, valid from this amount of energy (inclusive) being
	// used."
	MinKwh *Number
	// MaxKwh is max_kwh, number, optional: "Maximum consumed energy in kWh,
	// for example 50, valid until this amount of energy (exclusive) being
	// used."
	MaxKwh *Number
	// MinCurrent is min_current, number, optional: "Sum of the minimum
	// current (in Amperes) over all phases, for example 5."
	MinCurrent *Number
	// MaxCurrent is max_current, number, optional: "Sum of the maximum
	// current (in Amperes) over all phases, for example 20."
	MaxCurrent *Number
	// MinPower is min_power, number, optional: "Minimum power in kW, for
	// example 5."
	MinPower *Number
	// MaxPower is max_power, number, optional: "Maximum power in kW, for
	// example 20."
	MaxPower *Number
	// MinDuration is min_duration, int, optional: "Minimum duration in
	// seconds the Charging Session MUST last (inclusive)."
	MinDuration *int
	// MaxDuration is max_duration, int, optional: "Maximum duration in
	// seconds the Charging Session MUST last (exclusive)."
	MaxDuration *int
	// DayOfWeek is day_of_week, items of type [DayOfWeek], a list that can be
	// empty: "Which day(s) of the week this TariffElement is active."
	DayOfWeek []DayOfWeek
	// Reservation is reservation, [ReservationRestrictionType], optional:
	// "When this field is present, the TariffElement describes reservation
	// costs."
	Reservation *ReservationRestrictionType
}

// TariffRestrictions is the OCPI 2.3.0 class TariffRestrictions: "A
// TariffRestrictions object describes if and when a Tariff Element becomes
// active or inactive during a Charging Session."
//
// "When more than one restriction is set, they are to be treated as a logical
// AND."
//
// Times and dates are in the time zone of the Location. The constructor checks
// the format of a date with the regular expression of the spec, so it accepts
// 2023-02-31. It does not compare the start with the end: a period can wrap
// around to the next day.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, TariffRestrictions class.
type TariffRestrictions struct {
	startTime   *String5
	endTime     *String5
	startDate   *String10
	endDate     *String10
	minKwh      *Number
	maxKwh      *Number
	minCurrent  *Number
	maxCurrent  *Number
	minPower    *Number
	maxPower    *Number
	minDuration *int
	maxDuration *int
	dayOfWeek   []DayOfWeek
	reservation *ReservationRestrictionType
}

// NewTariffRestrictions creates a [TariffRestrictions].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] or [ErrInvalidValue] if StartTime or EndTime is set and
//     is not a time from 00:00 to 23:59. "#NA" is accepted, as in any string
//     field.
//   - The same errors if StartDate or EndDate is set and does not have the
//     format of the spec, for example 2015-12-24. "#NA" is accepted.
//   - The same errors if an item of DayOfWeek, or Reservation if it is set, is
//     a value that the spec does not list.
func NewTariffRestrictions(
	fields TariffRestrictionsFields,
) (TariffRestrictions, error) {
	err := errors.Join(
		checkOptionalShapes(&fields),
		checkEnums("day_of_week", fields.DayOfWeek, ParseDayOfWeek),
		checkOptionalEnum(
			"reservation", fields.Reservation, ParseReservationRestrictionType,
		),
	)
	if err != nil {
		return TariffRestrictions{}, err
	}

	return TariffRestrictions{
		startTime:   copyPointer(fields.StartTime),
		endTime:     copyPointer(fields.EndTime),
		startDate:   copyPointer(fields.StartDate),
		endDate:     copyPointer(fields.EndDate),
		minKwh:      copyPointer(fields.MinKwh),
		maxKwh:      copyPointer(fields.MaxKwh),
		minCurrent:  copyPointer(fields.MinCurrent),
		maxCurrent:  copyPointer(fields.MaxCurrent),
		minPower:    copyPointer(fields.MinPower),
		maxPower:    copyPointer(fields.MaxPower),
		minDuration: copyPointer(fields.MinDuration),
		maxDuration: copyPointer(fields.MaxDuration),
		dayOfWeek:   copyList(fields.DayOfWeek),
		reservation: copyPointer(fields.Reservation),
	}, nil
}

// dateShape is the regular expression of the spec. "#NA" stands for a date that
// cannot be filled.
var dateShape = regexp.MustCompile(
	`^([12][0-9]{3}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])|#NA)$`,
)

// checkOptionalShapes checks the format of the times and the dates that are
// set.
func checkOptionalShapes(fields *TariffRestrictionsFields) error {
	const section = "Tariffs, TariffRestrictions"

	timeRule := textRule{
		typeName: "string(5)", section: section,
		rule: "the format must be ([0-1][0-9]|2[0-3]):[0-5][0-9]",
	}
	dateRule := textRule{
		typeName: "string(10)", section: section,
		rule: "the format must be ([12][0-9]{3})-(0[1-9]|1[0-2])-" +
			"(0[1-9]|[12][0-9]|3[01])",
	}

	return errors.Join(
		checkOptionalShape("start_time", fields.StartTime, timeShape, timeRule),
		checkOptionalShape("end_time", fields.EndTime, timeShape, timeRule),
		checkOptionalShape("start_date", fields.StartDate, dateShape, dateRule),
		checkOptionalShape("end_date", fields.EndDate, dateShape, dateRule),
	)
}

// StartTime returns a copy of the field start_time, or nil if it is absent.
func (t TariffRestrictions) StartTime() *String5 {
	return copyPointer(t.startTime)
}

// EndTime returns a copy of the field end_time, or nil if it is absent.
func (t TariffRestrictions) EndTime() *String5 { return copyPointer(t.endTime) }

// StartDate returns a copy of the field start_date, or nil if it is absent.
func (t TariffRestrictions) StartDate() *String10 {
	return copyPointer(t.startDate)
}

// EndDate returns a copy of the field end_date, or nil if it is absent.
func (t TariffRestrictions) EndDate() *String10 {
	return copyPointer(t.endDate)
}

// MinKwh returns a copy of the field min_kwh, or nil if it is absent.
func (t TariffRestrictions) MinKwh() *Number { return copyPointer(t.minKwh) }

// MaxKwh returns a copy of the field max_kwh, or nil if it is absent.
func (t TariffRestrictions) MaxKwh() *Number { return copyPointer(t.maxKwh) }

// MinCurrent returns a copy of the field min_current, or nil if it is absent.
func (t TariffRestrictions) MinCurrent() *Number {
	return copyPointer(t.minCurrent)
}

// MaxCurrent returns a copy of the field max_current, or nil if it is absent.
func (t TariffRestrictions) MaxCurrent() *Number {
	return copyPointer(t.maxCurrent)
}

// MinPower returns a copy of the field min_power, or nil if it is absent.
func (t TariffRestrictions) MinPower() *Number {
	return copyPointer(t.minPower)
}

// MaxPower returns a copy of the field max_power, or nil if it is absent.
func (t TariffRestrictions) MaxPower() *Number {
	return copyPointer(t.maxPower)
}

// MinDuration returns a copy of the field min_duration, or nil if it is
// absent.
func (t TariffRestrictions) MinDuration() *int {
	return copyPointer(t.minDuration)
}

// MaxDuration returns a copy of the field max_duration, or nil if it is
// absent.
func (t TariffRestrictions) MaxDuration() *int {
	return copyPointer(t.maxDuration)
}

// DayOfWeek returns a copy of the field day_of_week, or nil if the list is
// empty.
func (t TariffRestrictions) DayOfWeek() []DayOfWeek {
	return copyList(t.dayOfWeek)
}

// Reservation returns a copy of the field reservation, or nil if it is absent.
func (t TariffRestrictions) Reservation() *ReservationRestrictionType {
	return copyPointer(t.reservation)
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (t TariffRestrictions) String() string {
	text := newClassText("TariffRestrictions")
	addOptional(text, "start_time", t.startTime)
	addOptional(text, "end_time", t.endTime)
	addOptional(text, "start_date", t.startDate)
	addOptional(text, "end_date", t.endDate)
	addOptional(text, "min_kwh", t.minKwh)
	addOptional(text, "max_kwh", t.maxKwh)
	addOptional(text, "min_current", t.minCurrent)
	addOptional(text, "max_current", t.maxCurrent)
	addOptional(text, "min_power", t.minPower)
	addOptional(text, "max_power", t.maxPower)
	text.addOptionalInt("min_duration", t.minDuration)
	text.addOptionalInt("max_duration", t.maxDuration)
	text.addList("day_of_week", len(t.dayOfWeek))
	addOptional(text, "reservation", t.reservation)

	return text.String()
}
