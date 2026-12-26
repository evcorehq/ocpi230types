package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingPreferencesResponse("")

// ChargingPreferencesResponse is the OCPI 2.3.0 enum
// ChargingPreferencesResponse: "An enum with possible responses to a PUT
// Charging Preferences request."
//
// Spec: OCPI 2.3.0 Edition 2, Sessions, ChargingPreferencesResponse enum.
type ChargingPreferencesResponse string

// The values of [ChargingPreferencesResponse], as OCPI 2.3.0 Edition 2 lists
// them in Sessions, ChargingPreferencesResponse enum.
const (
	// ChargingPreferencesResponseAccepted is "ACCEPTED": "Charging
	// Preferences accepted, EVSE will try to accomplish them, although this
	// is no guarantee that they will be fulfilled."
	ChargingPreferencesResponseAccepted ChargingPreferencesResponse = "ACCEPTED"
	// ChargingPreferencesResponseDepartureRequired is "DEPARTURE_REQUIRED":
	// "CPO requires departure_time to be able to perform Charging Preference
	// based Smart Charging."
	ChargingPreferencesResponseDepartureRequired ChargingPreferencesResponse = "DEPARTURE_REQUIRED"
	// ChargingPreferencesResponseEnergyNeedRequired is
	// "ENERGY_NEED_REQUIRED": "CPO requires energy_need to be able to perform
	// Charging Preference based Smart Charging."
	ChargingPreferencesResponseEnergyNeedRequired ChargingPreferencesResponse = "ENERGY_NEED_REQUIRED"
	// ChargingPreferencesResponseNotPossible is "NOT_POSSIBLE": "Charging
	// Preferences contain a demand that the EVSE knows it cannot fulfill."
	ChargingPreferencesResponseNotPossible ChargingPreferencesResponse = "NOT_POSSIBLE"
	// ChargingPreferencesResponseProfileTypeNotSupported is
	// "PROFILE_TYPE_NOT_SUPPORTED": "profile_type contains a value that is
	// not supported by the EVSE."
	ChargingPreferencesResponseProfileTypeNotSupported ChargingPreferencesResponse = "PROFILE_TYPE_NOT_SUPPORTED"
)

// IsValid reports whether the spec lists the value.
func (c ChargingPreferencesResponse) IsValid() bool {
	switch c {
	case ChargingPreferencesResponseAccepted,
		ChargingPreferencesResponseDepartureRequired,
		ChargingPreferencesResponseEnergyNeedRequired,
		ChargingPreferencesResponseNotPossible,
		ChargingPreferencesResponseProfileTypeNotSupported:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingPreferencesResponse) String() string { return string(c) }

// ParseChargingPreferencesResponse returns the [ChargingPreferencesResponse]
// whose value is exactly input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseChargingPreferencesResponse(
	input string,
) (ChargingPreferencesResponse, error) {
	return parseEnum[ChargingPreferencesResponse](
		input, "ChargingPreferencesResponse",
		"Sessions, ChargingPreferencesResponse",
	)
}
