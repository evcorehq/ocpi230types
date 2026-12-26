package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = EnergySourceCategory("")

// EnergySourceCategory is the OCPI 2.3.0 enum EnergySourceCategory:
// "Categories of energy sources."
//
// Spec: OCPI 2.3.0 Edition 2, Locations, EnergySourceCategory enum.
type EnergySourceCategory string

// The values of [EnergySourceCategory], as OCPI 2.3.0 Edition 2 lists them in
// Locations, EnergySourceCategory enum.
const (
	// EnergySourceCategoryNuclear is "NUCLEAR": "Nuclear power sources."
	EnergySourceCategoryNuclear EnergySourceCategory = "NUCLEAR"
	// EnergySourceCategoryGeneralFossil is "GENERAL_FOSSIL": "All kinds of
	// fossil power sources."
	EnergySourceCategoryGeneralFossil EnergySourceCategory = "GENERAL_FOSSIL"
	// EnergySourceCategoryCoal is "COAL": "Fossil power from coal."
	EnergySourceCategoryCoal EnergySourceCategory = "COAL"
	// EnergySourceCategoryGas is "GAS": "Fossil power from gas."
	EnergySourceCategoryGas EnergySourceCategory = "GAS"
	// EnergySourceCategoryGeneralGreen is "GENERAL_GREEN": "All kinds of
	// regenerative power sources."
	EnergySourceCategoryGeneralGreen EnergySourceCategory = "GENERAL_GREEN"
	// EnergySourceCategorySolar is "SOLAR": "Regenerative power from PV."
	EnergySourceCategorySolar EnergySourceCategory = "SOLAR"
	// EnergySourceCategoryWind is "WIND": "Regenerative power from wind
	// turbines."
	EnergySourceCategoryWind EnergySourceCategory = "WIND"
	// EnergySourceCategoryWater is "WATER": "Regenerative power from water
	// turbines."
	EnergySourceCategoryWater EnergySourceCategory = "WATER"
)

// IsValid reports whether the spec lists the value.
func (e EnergySourceCategory) IsValid() bool {
	switch e {
	case EnergySourceCategoryNuclear, EnergySourceCategoryGeneralFossil,
		EnergySourceCategoryCoal, EnergySourceCategoryGas,
		EnergySourceCategoryGeneralGreen, EnergySourceCategorySolar,
		EnergySourceCategoryWind, EnergySourceCategoryWater:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e EnergySourceCategory) String() string { return string(e) }

// ParseEnergySourceCategory returns the [EnergySourceCategory] whose value is
// exactly input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseEnergySourceCategory(input string) (EnergySourceCategory, error) {
	return parseEnum[EnergySourceCategory](
		input, "EnergySourceCategory", "Locations, EnergySourceCategory",
	)
}
