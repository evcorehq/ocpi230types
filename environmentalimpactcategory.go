package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = EnvironmentalImpactCategory("")

// EnvironmentalImpactCategory is the OCPI 2.3.0 OpenEnum
// EnvironmentalImpactCategory: "Categories of environmental impact values."
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, EnvironmentalImpactCategory OpenEnum.
type EnvironmentalImpactCategory string

// The values of [EnvironmentalImpactCategory] that OCPI 2.3.0 Edition 2 lists
// in Locations, EnvironmentalImpactCategory OpenEnum.
const (
	// EnvironmentalImpactCategoryNuclearWaste is "NUCLEAR_WASTE": "Produced
	// nuclear waste in grams per kilowatthour."
	EnvironmentalImpactCategoryNuclearWaste EnvironmentalImpactCategory = "NUCLEAR_WASTE"
	// EnvironmentalImpactCategoryCarbonDioxide is "CARBON_DIOXIDE":
	// "Exhausted carbon dioxide in grams per kilowatthour."
	EnvironmentalImpactCategoryCarbonDioxide EnvironmentalImpactCategory = "CARBON_DIOXIDE"
)

// IsKnown reports whether the spec lists the value.
func (e EnvironmentalImpactCategory) IsKnown() bool {
	switch e {
	case EnvironmentalImpactCategoryNuclearWaste,
		EnvironmentalImpactCategoryCarbonDioxide:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e EnvironmentalImpactCategory) String() string { return string(e) }

// ParseEnvironmentalImpactCategory returns the [EnvironmentalImpactCategory]
// whose value is input. It accepts a value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseEnvironmentalImpactCategory(
	input string,
) (EnvironmentalImpactCategory, error) {
	return parseOpenEnum[EnvironmentalImpactCategory](
		input, "EnvironmentalImpactCategory",
		"Locations, EnvironmentalImpactCategory",
	)
}
