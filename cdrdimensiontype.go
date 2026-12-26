package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CdrDimensionType("")

// CdrDimensionType is the OCPI 2.3.0 enum CdrDimensionType: "This enumeration
// contains allowed values for CdrDimensions, which are used to define
// dimensions of ChargingPeriods in both CDRs and Sessions."
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, CdrDimensionType enum.
type CdrDimensionType string

// The values of [CdrDimensionType], as OCPI 2.3.0 Edition 2 lists them in
// CDRs, CdrDimensionType enum.
const (
	// CdrDimensionTypeCurrent is "CURRENT": "Average charging current during
	// this ChargingPeriod: defined in A (Ampere). When negative, the current
	// is flowing from the EV to the grid." Only for Sessions, not for CDRs.
	CdrDimensionTypeCurrent CdrDimensionType = "CURRENT"
	// CdrDimensionTypeEnergy is "ENERGY": "Total amount of energy
	// (dis-)charged during this ChargingPeriod: defined in kWh. When
	// negative, more energy was feed into the grid then charged into the EV.
	// Default step_size is 1."
	CdrDimensionTypeEnergy CdrDimensionType = "ENERGY"
	// CdrDimensionTypeEnergyExport is "ENERGY_EXPORT": "Total amount of
	// energy feed back into the grid: defined in kWh." Only for Sessions, not
	// for CDRs.
	CdrDimensionTypeEnergyExport CdrDimensionType = "ENERGY_EXPORT"
	// CdrDimensionTypeEnergyImport is "ENERGY_IMPORT": "Total amount of
	// energy charged, defined in kWh." Only for Sessions, not for CDRs.
	CdrDimensionTypeEnergyImport CdrDimensionType = "ENERGY_IMPORT"
	// CdrDimensionTypeMaxCurrent is "MAX_CURRENT": "Sum of the maximum
	// current over all phases, reached during this ChargingPeriod: defined in
	// A (Ampere)."
	CdrDimensionTypeMaxCurrent CdrDimensionType = "MAX_CURRENT"
	// CdrDimensionTypeMinCurrent is "MIN_CURRENT": "Sum of the minimum
	// current over all phases, reached during this ChargingPeriod, when
	// negative, current has flowed from the EV to the grid. Defined in A
	// (Ampere)."
	CdrDimensionTypeMinCurrent CdrDimensionType = "MIN_CURRENT"
	// CdrDimensionTypeMaxPower is "MAX_POWER": "Maximum power reached during
	// this ChargingPeriod: defined in kW (Kilowatt)."
	CdrDimensionTypeMaxPower CdrDimensionType = "MAX_POWER"
	// CdrDimensionTypeMinPower is "MIN_POWER": "Minimum power reached during
	// this ChargingPeriod: defined in kW (Kilowatt), when negative, the power
	// has flowed from the EV to the grid."
	CdrDimensionTypeMinPower CdrDimensionType = "MIN_POWER"
	// CdrDimensionTypeParkingTime is "PARKING_TIME": "Time in this
	// ChargingPeriod during which the vehicle is not requesting power.
	// Defined in hours, default step_size multiplier is 1 second."
	CdrDimensionTypeParkingTime CdrDimensionType = "PARKING_TIME"
	// CdrDimensionTypePower is "POWER": "Average power during this
	// ChargingPeriod: defined in kW (Kilowatt). When negative, the power is
	// flowing from the EV to the grid." Only for Sessions, not for CDRs.
	CdrDimensionTypePower CdrDimensionType = "POWER"
	// CdrDimensionTypeReservationTime is "RESERVATION_TIME": "Time in this
	// ChargingPeriod during which the EVSE has been reserved and not yet been
	// in use for this customer: defined in hours, default step_size
	// multiplier is 1 second."
	CdrDimensionTypeReservationTime CdrDimensionType = "RESERVATION_TIME"
	// CdrDimensionTypeStateOfCharge is "STATE_OF_CHARGE": "Current state of
	// charge of the EV, in percentage, values allowed: 0 to 100." Only for
	// Sessions, not for CDRs.
	CdrDimensionTypeStateOfCharge CdrDimensionType = "STATE_OF_CHARGE"
	// CdrDimensionTypeTime is "TIME": "Time charging in this ChargingPeriod.
	// Defined in hours, default step_size multiplier is 1 second."
	CdrDimensionTypeTime CdrDimensionType = "TIME"
)

// IsValid reports whether the spec lists the value.
func (c CdrDimensionType) IsValid() bool {
	switch c {
	case CdrDimensionTypeCurrent, CdrDimensionTypeEnergy,
		CdrDimensionTypeEnergyExport, CdrDimensionTypeEnergyImport,
		CdrDimensionTypeMaxCurrent, CdrDimensionTypeMinCurrent,
		CdrDimensionTypeMaxPower, CdrDimensionTypeMinPower,
		CdrDimensionTypeParkingTime, CdrDimensionTypePower,
		CdrDimensionTypeReservationTime, CdrDimensionTypeStateOfCharge,
		CdrDimensionTypeTime:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CdrDimensionType) String() string { return string(c) }

// ParseCdrDimensionType returns the [CdrDimensionType] whose value is exactly
// input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseCdrDimensionType(input string) (CdrDimensionType, error) {
	return parseEnum[CdrDimensionType](
		input, "CdrDimensionType", "CDRs, CdrDimensionType",
	)
}
