package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = EVSEPosition("")

// EVSEPosition is the OCPI 2.3.0 enum EVSEPosition: "The position of an EVSE
// relative to the EVSE's parking space."
//
// For streetside parking, "the CPO can assume the vehicle is facing the same
// way as traffic on the side of the road that the EVSE is on." For a space
// that leads sideways from a roadway, "the CPO can assume the vehicle is
// parking with the nose away from the roadway".
//
// Spec: OCPI 2.3.0 Edition 2, Locations, EVSEPosition enum.
type EVSEPosition string

// The values of [EVSEPosition], as OCPI 2.3.0 Edition 2 lists them in
// Locations, EVSEPosition enum.
const (
	// EVSEPositionLeft is "LEFT": "The EVSE is to the left of the vehicle."
	EVSEPositionLeft EVSEPosition = "LEFT"
	// EVSEPositionRight is "RIGHT": "The EVSE is to the right of the vehicle
	// when parked."
	EVSEPositionRight EVSEPosition = "RIGHT"
	// EVSEPositionCenter is "CENTER": "The EVSE is at the center of the
	// impassable narrow end of a parking space."
	EVSEPositionCenter EVSEPosition = "CENTER"
)

// IsValid reports whether the spec lists the value.
func (e EVSEPosition) IsValid() bool {
	switch e {
	case EVSEPositionLeft, EVSEPositionRight, EVSEPositionCenter:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e EVSEPosition) String() string { return string(e) }

// ParseEVSEPosition returns the [EVSEPosition] whose value is exactly input.
// The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseEVSEPosition(input string) (EVSEPosition, error) {
	return parseEnum[EVSEPosition](
		input, "EVSEPosition", "Locations, EVSEPosition",
	)
}
