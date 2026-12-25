package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = PowerType("")

// PowerType is the OCPI 2.3.0 enum PowerType: the kind of current that a
// connector gives.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, PowerType enum.
type PowerType string

// The values of [PowerType], as OCPI 2.3.0 Edition 2 lists them in Locations,
// PowerType enum.
const (
	// PowerTypeAC1Phase is "AC_1_PHASE": "AC single phase."
	PowerTypeAC1Phase PowerType = "AC_1_PHASE"
	// PowerTypeAC2Phase is "AC_2_PHASE": "AC two phases, only two of the
	// three available phases connected."
	PowerTypeAC2Phase PowerType = "AC_2_PHASE"
	// PowerTypeAC2PhaseSplit is "AC_2_PHASE_SPLIT": "AC two phases using
	// split phase system."
	PowerTypeAC2PhaseSplit PowerType = "AC_2_PHASE_SPLIT"
	// PowerTypeAC3Phase is "AC_3_PHASE": "AC three phases."
	PowerTypeAC3Phase PowerType = "AC_3_PHASE"
	// PowerTypeDC is "DC": "Direct Current."
	PowerTypeDC PowerType = "DC"
)

// IsValid reports whether the spec lists the value.
func (p PowerType) IsValid() bool {
	switch p {
	case PowerTypeAC1Phase, PowerTypeAC2Phase, PowerTypeAC2PhaseSplit,
		PowerTypeAC3Phase, PowerTypeDC:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p PowerType) String() string { return string(p) }

// ParsePowerType returns the [PowerType] whose value is exactly input. The
// match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParsePowerType(input string) (PowerType, error) {
	return parseEnum[PowerType](
		input, "PowerType", "Locations, PowerType",
	)
}
