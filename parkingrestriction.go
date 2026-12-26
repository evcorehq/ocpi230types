package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ParkingRestriction("")

// ParkingRestriction is the OCPI 2.3.0 OpenEnum ParkingRestriction: "This
// value, if provided, represents the restriction to the parking spot for
// different purposes."
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, ParkingRestriction OpenEnum.
type ParkingRestriction string

// The values of [ParkingRestriction] that OCPI 2.3.0 Edition 2 lists in
// Locations, ParkingRestriction OpenEnum.
const (
	// ParkingRestrictionCustomers is "CUSTOMERS": "Parking spot for customers
	// or guests only, for example in case of a hotel or shop."
	ParkingRestrictionCustomers ParkingRestriction = "CUSTOMERS"
	// ParkingRestrictionDisabled is "DISABLED": "Reserved parking spot for
	// disabled people with valid ID."
	ParkingRestrictionDisabled ParkingRestriction = "DISABLED"
	// ParkingRestrictionEmployees is "EMPLOYEES": "Parking only for people
	// who work at a site, building, or complex that the Location belongs to."
	ParkingRestrictionEmployees ParkingRestriction = "EMPLOYEES"
	// ParkingRestrictionEVOnly is "EV_ONLY": "Reserved parking spot for
	// electric vehicles."
	ParkingRestrictionEVOnly ParkingRestriction = "EV_ONLY"
	// ParkingRestrictionMotorcycles is "MOTORCYCLES": "Parking spot only
	// suitable for (electric) motorcycles or scooters."
	ParkingRestrictionMotorcycles ParkingRestriction = "MOTORCYCLES"
	// ParkingRestrictionPlugged is "PLUGGED": "Parking is only allowed while
	// plugged in (charging)."
	ParkingRestrictionPlugged ParkingRestriction = "PLUGGED"
	// ParkingRestrictionTaxis is "TAXIS": "Parking only for taxi vehicles."
	ParkingRestrictionTaxis ParkingRestriction = "TAXIS"
	// ParkingRestrictionTenants is "TENANTS": "Parking only for people who
	// live in a complex that the Location belongs to."
	ParkingRestrictionTenants ParkingRestriction = "TENANTS"
)

// IsKnown reports whether the spec lists the value.
func (p ParkingRestriction) IsKnown() bool {
	switch p {
	case ParkingRestrictionCustomers, ParkingRestrictionDisabled,
		ParkingRestrictionEmployees, ParkingRestrictionEVOnly,
		ParkingRestrictionMotorcycles, ParkingRestrictionPlugged,
		ParkingRestrictionTaxis, ParkingRestrictionTenants:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p ParkingRestriction) String() string { return string(p) }

// ParseParkingRestriction returns the [ParkingRestriction] whose value is
// input. It accepts a value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseParkingRestriction(input string) (ParkingRestriction, error) {
	return parseOpenEnum[ParkingRestriction](
		input, "ParkingRestriction", "Locations, ParkingRestriction",
	)
}
