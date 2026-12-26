package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReservationRestrictionType("")

// ReservationRestrictionType is the OCPI 2.3.0 enum
// ReservationRestrictionType: the kind of reservation costs that a Tariff
// Element describes.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, ReservationRestrictionType enum.
type ReservationRestrictionType string

// The values of [ReservationRestrictionType], as OCPI 2.3.0 Edition 2 lists
// them in Tariffs, ReservationRestrictionType enum.
const (
	// ReservationRestrictionTypeReservation is "RESERVATION": "Used in Tariff
	// Elements to describe costs for a reservation."
	ReservationRestrictionTypeReservation ReservationRestrictionType = "RESERVATION"
	// ReservationRestrictionTypeReservationExpires is "RESERVATION_EXPIRES":
	// "Used in Tariff Elements to describe costs for a reservation that
	// expires (i.e. driver does not start a charging session before
	// expiry_date of the reservation)."
	ReservationRestrictionTypeReservationExpires ReservationRestrictionType = "RESERVATION_EXPIRES"
)

// IsValid reports whether the spec lists the value.
func (r ReservationRestrictionType) IsValid() bool {
	switch r {
	case ReservationRestrictionTypeReservation,
		ReservationRestrictionTypeReservationExpires:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ReservationRestrictionType) String() string {
	return string(r)
}

// ParseReservationRestrictionType returns the [ReservationRestrictionType]
// whose value is exactly input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseReservationRestrictionType(
	input string,
) (ReservationRestrictionType, error) {
	return parseEnum[ReservationRestrictionType](
		input, "ReservationRestrictionType",
		"Tariffs, ReservationRestrictionType",
	)
}
