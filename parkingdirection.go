package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ParkingDirection("")

// ParkingDirection is the OCPI 2.3.0 enum ParkingDirection: "Indicates the
// direction in which parking occurs relative to the roadway on which vehicles
// approach the EVSE."
//
// Spec: OCPI 2.3.0 Edition 2, Locations, ParkingDirection enum.
type ParkingDirection string

// The values of [ParkingDirection], as OCPI 2.3.0 Edition 2 lists them in
// Locations, ParkingDirection enum.
const (
	// ParkingDirectionParallel is "PARALLEL": "Parking happens parallel to
	// the roadway on which vehicles approach the EVSE."
	ParkingDirectionParallel ParkingDirection = "PARALLEL"
	// ParkingDirectionPerpendicular is "PERPENDICULAR": "Parking happens
	// perpendicular to the roadway on which vehicles approach the EVSE."
	ParkingDirectionPerpendicular ParkingDirection = "PERPENDICULAR"
	// ParkingDirectionAngle is "ANGLE": "Parking happens at an angle to the
	// roadway on which vehicles approach the EVSE (i.e. echelon parking)."
	ParkingDirectionAngle ParkingDirection = "ANGLE"
)

// IsValid reports whether the spec lists the value.
func (p ParkingDirection) IsValid() bool {
	switch p {
	case ParkingDirectionParallel, ParkingDirectionPerpendicular,
		ParkingDirectionAngle:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p ParkingDirection) String() string { return string(p) }

// ParseParkingDirection returns the [ParkingDirection] whose value is exactly
// input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseParkingDirection(input string) (ParkingDirection, error) {
	return parseEnum[ParkingDirection](
		input, "ParkingDirection", "Locations, ParkingDirection",
	)
}
