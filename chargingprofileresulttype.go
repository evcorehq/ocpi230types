package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfileResultType("")

// ChargingProfileResultType is the OCPI 2.3.0 enum ChargingProfileResultType:
// "Result of a ChargingProfile request that the EVSE sends via the CPO to the
// eMSP."
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ChargingProfileResultType
// enum.
type ChargingProfileResultType string

// The values of [ChargingProfileResultType], as OCPI 2.3.0 Edition 2 lists
// them in Charging Profiles, ChargingProfileResultType enum.
const (
	// ChargingProfileResultTypeAccepted is "ACCEPTED": "ChargingProfile
	// request accepted by the EVSE."
	ChargingProfileResultTypeAccepted ChargingProfileResultType = "ACCEPTED"
	// ChargingProfileResultTypeRejected is "REJECTED": "ChargingProfile
	// request rejected by the EVSE."
	ChargingProfileResultTypeRejected ChargingProfileResultType = "REJECTED"
	// ChargingProfileResultTypeUnknown is "UNKNOWN": "No Charging Profile(s)
	// were found by the EVSE matching the request."
	ChargingProfileResultTypeUnknown ChargingProfileResultType = "UNKNOWN"
)

// IsValid reports whether the spec lists the value.
func (c ChargingProfileResultType) IsValid() bool {
	switch c {
	case ChargingProfileResultTypeAccepted, ChargingProfileResultTypeRejected,
		ChargingProfileResultTypeUnknown:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfileResultType) String() string { return string(c) }

// ParseChargingProfileResultType returns the [ChargingProfileResultType] whose
// value is exactly input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseChargingProfileResultType(
	input string,
) (ChargingProfileResultType, error) {
	return parseEnum[ChargingProfileResultType](
		input, "ChargingProfileResultType",
		"Charging Profiles, ChargingProfileResultType",
	)
}
