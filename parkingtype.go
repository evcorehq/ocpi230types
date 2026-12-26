package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ParkingType("")

// ParkingType is the OCPI 2.3.0 OpenEnum ParkingType: "Reflects the general
// type of the charge point's location. May be used for user information."
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, ParkingType OpenEnum.
type ParkingType string

// The values of [ParkingType] that OCPI 2.3.0 Edition 2 lists in Locations,
// ParkingType OpenEnum.
const (
	// ParkingTypeAlongMotorway is "ALONG_MOTORWAY": "Location on a parking
	// facility/rest area along a motorway, freeway, interstate, highway etc."
	ParkingTypeAlongMotorway ParkingType = "ALONG_MOTORWAY"
	// ParkingTypeParkingGarage is "PARKING_GARAGE": "Multistorey car park."
	ParkingTypeParkingGarage ParkingType = "PARKING_GARAGE"
	// ParkingTypeParkingLot is "PARKING_LOT": "A cleared area that is
	// intended for parking vehicles, i.e. at super markets, bars, etc."
	ParkingTypeParkingLot ParkingType = "PARKING_LOT"
	// ParkingTypeOnDriveway is "ON_DRIVEWAY": "Location is on the driveway of
	// a house/building."
	ParkingTypeOnDriveway ParkingType = "ON_DRIVEWAY"
	// ParkingTypeOnStreet is "ON_STREET": "Parking in public space along a
	// street."
	ParkingTypeOnStreet ParkingType = "ON_STREET"
	// ParkingTypeUndergroundGarage is "UNDERGROUND_GARAGE": "Multistorey car
	// park, mainly underground."
	ParkingTypeUndergroundGarage ParkingType = "UNDERGROUND_GARAGE"
)

// IsKnown reports whether the spec lists the value.
func (p ParkingType) IsKnown() bool {
	switch p {
	case ParkingTypeAlongMotorway, ParkingTypeParkingGarage,
		ParkingTypeParkingLot, ParkingTypeOnDriveway, ParkingTypeOnStreet,
		ParkingTypeUndergroundGarage:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p ParkingType) String() string { return string(p) }

// ParseParkingType returns the [ParkingType] whose value is input. It accepts
// a value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseParkingType(input string) (ParkingType, error) {
	return parseOpenEnum[ParkingType](
		input, "ParkingType", "Locations, ParkingType",
	)
}
