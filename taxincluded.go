package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TaxIncluded("")

// TaxIncluded is the OCPI 2.3.0 enum TaxIncluded: "Describes if tax may have
// to be added to the amounts in a Tariff."
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, TaxIncluded enum.
type TaxIncluded string

// The values of [TaxIncluded], as OCPI 2.3.0 Edition 2 lists them in Tariffs,
// TaxIncluded enum.
const (
	// TaxIncludedYes is "YES": "Taxes are included in the prices in this
	// Tariff."
	TaxIncludedYes TaxIncluded = "YES"
	// TaxIncludedNo is "NO": "Taxes are not included, and will be added on
	// top of the prices in this Tariff."
	TaxIncludedNo TaxIncluded = "NO"
	// TaxIncludedNA is "N/A": "No taxes are applicable to this Tariff."
	TaxIncludedNA TaxIncluded = "N/A"
)

// IsValid reports whether the spec lists the value.
func (t TaxIncluded) IsValid() bool {
	switch t {
	case TaxIncludedYes, TaxIncludedNo, TaxIncludedNA:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TaxIncluded) String() string { return string(t) }

// ParseTaxIncluded returns the [TaxIncluded] whose value is exactly input. The
// match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseTaxIncluded(input string) (TaxIncluded, error) {
	return parseEnum[TaxIncluded](
		input, "TaxIncluded", "Tariffs, TaxIncluded",
	)
}
