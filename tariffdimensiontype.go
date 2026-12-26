package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TariffDimensionType("")

// TariffDimensionType is the OCPI 2.3.0 enum TariffDimensionType: what a Price
// Component puts a price on.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, TariffDimensionType enum.
type TariffDimensionType string

// The values of [TariffDimensionType], as OCPI 2.3.0 Edition 2 lists them in
// Tariffs, TariffDimensionType enum.
const (
	// TariffDimensionTypeEnergy is "ENERGY": "Defined in kWh, step_size
	// multiplier: 1 Wh".
	TariffDimensionTypeEnergy TariffDimensionType = "ENERGY"
	// TariffDimensionTypeFlat is "FLAT": "Flat fee without unit for
	// step_size".
	TariffDimensionTypeFlat TariffDimensionType = "FLAT"
	// TariffDimensionTypeParkingTime is "PARKING_TIME": "Time not charging:
	// defined in hours, step_size multiplier: 1 second".
	TariffDimensionTypeParkingTime TariffDimensionType = "PARKING_TIME"
	// TariffDimensionTypeTime is "TIME": "Time charging: defined in hours,
	// step_size multiplier: 1 second +".
	TariffDimensionTypeTime TariffDimensionType = "TIME"
)

// IsValid reports whether the spec lists the value.
func (t TariffDimensionType) IsValid() bool {
	switch t {
	case TariffDimensionTypeEnergy, TariffDimensionTypeFlat,
		TariffDimensionTypeParkingTime, TariffDimensionTypeTime:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TariffDimensionType) String() string { return string(t) }

// ParseTariffDimensionType returns the [TariffDimensionType] whose value is
// exactly input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseTariffDimensionType(input string) (TariffDimensionType, error) {
	return parseEnum[TariffDimensionType](
		input, "TariffDimensionType", "Tariffs, TariffDimensionType",
	)
}
