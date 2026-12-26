package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ProfileType("")

// ProfileType is the OCPI 2.3.0 enum ProfileType: "Different smart charging
// profile types."
//
// Spec: OCPI 2.3.0 Edition 2, Sessions, ProfileType enum.
type ProfileType string

// The values of [ProfileType], as OCPI 2.3.0 Edition 2 lists them in Sessions,
// ProfileType enum.
const (
	// ProfileTypeCheap is "CHEAP": "Driver wants to use the cheapest charging
	// profile possible."
	ProfileTypeCheap ProfileType = "CHEAP"
	// ProfileTypeFast is "FAST": "Driver wants his EV charged as quickly as
	// possible and is willing to pay a premium for this, if needed."
	ProfileTypeFast ProfileType = "FAST"
	// ProfileTypeGreen is "GREEN": "Driver wants his EV charged with as much
	// regenerative (green) energy as possible."
	ProfileTypeGreen ProfileType = "GREEN"
	// ProfileTypeRegular is "REGULAR": "Driver does not have special
	// preferences."
	ProfileTypeRegular ProfileType = "REGULAR"
)

// IsValid reports whether the spec lists the value.
func (p ProfileType) IsValid() bool {
	switch p {
	case ProfileTypeCheap, ProfileTypeFast, ProfileTypeGreen,
		ProfileTypeRegular:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p ProfileType) String() string { return string(p) }

// ParseProfileType returns the [ProfileType] whose value is exactly input. The
// match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseProfileType(input string) (ProfileType, error) {
	return parseEnum[ProfileType](
		input, "ProfileType", "Sessions, ProfileType",
	)
}
