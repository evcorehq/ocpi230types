package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingRateUnit("")

// ChargingRateUnit is the OCPI 2.3.0 enum ChargingRateUnit: "Unit in which a
// charging profile is defined."
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ChargingRateUnit enum.
type ChargingRateUnit string

// The values of [ChargingRateUnit], as OCPI 2.3.0 Edition 2 lists them in
// Charging Profiles, ChargingRateUnit enum.
const (
	// ChargingRateUnitW is "W": "Watts (power) +".
	ChargingRateUnitW ChargingRateUnit = "W"
	// ChargingRateUnitA is "A": "Amperes (current) +".
	ChargingRateUnitA ChargingRateUnit = "A"
)

// IsValid reports whether the spec lists the value.
func (c ChargingRateUnit) IsValid() bool {
	switch c {
	case ChargingRateUnitW, ChargingRateUnitA:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingRateUnit) String() string { return string(c) }

// ParseChargingRateUnit returns the [ChargingRateUnit] whose value is exactly
// input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseChargingRateUnit(input string) (ChargingRateUnit, error) {
	return parseEnum[ChargingRateUnit](
		input, "ChargingRateUnit", "Charging Profiles, ChargingRateUnit",
	)
}
