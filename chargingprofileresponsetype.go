package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfileResponseType("")

// ChargingProfileResponseType is the OCPI 2.3.0 enum
// ChargingProfileResponseType: "Response to the ChargingProfile request from
// the eMSP to the CPO."
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ChargingProfileResponseType
// enum.
type ChargingProfileResponseType string

// The values of [ChargingProfileResponseType], as OCPI 2.3.0 Edition 2 lists
// them in Charging Profiles, ChargingProfileResponseType enum.
const (
	// ChargingProfileResponseTypeAccepted is "ACCEPTED": "ChargingProfile
	// request accepted by the CPO, request will be forwarded to the EVSE."
	ChargingProfileResponseTypeAccepted ChargingProfileResponseType = "ACCEPTED"
	// ChargingProfileResponseTypeNotSupported is "NOT_SUPPORTED": "The
	// ChargingProfiles not supported by this CPO, Charge Point, EVSE etc."
	ChargingProfileResponseTypeNotSupported ChargingProfileResponseType = "NOT_SUPPORTED"
	// ChargingProfileResponseTypeRejected is "REJECTED": "ChargingProfile
	// request rejected by the CPO. (Session might not be from a customer of
	// the eMSP that send this request)".
	ChargingProfileResponseTypeRejected ChargingProfileResponseType = "REJECTED"
	// ChargingProfileResponseTypeTooOften is "TOO_OFTEN": "ChargingProfile
	// request rejected by the CPO, requests are send more often then
	// allowed."
	ChargingProfileResponseTypeTooOften ChargingProfileResponseType = "TOO_OFTEN"
	// ChargingProfileResponseTypeUnknownSession is "UNKNOWN_SESSION": "The
	// Session in the requested command is not known by this CPO."
	ChargingProfileResponseTypeUnknownSession ChargingProfileResponseType = "UNKNOWN_SESSION"
)

// IsValid reports whether the spec lists the value.
func (c ChargingProfileResponseType) IsValid() bool {
	switch c {
	case ChargingProfileResponseTypeAccepted,
		ChargingProfileResponseTypeNotSupported,
		ChargingProfileResponseTypeRejected,
		ChargingProfileResponseTypeTooOften,
		ChargingProfileResponseTypeUnknownSession:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfileResponseType) String() string { return string(c) }

// ParseChargingProfileResponseType returns the [ChargingProfileResponseType]
// whose value is exactly input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseChargingProfileResponseType(
	input string,
) (ChargingProfileResponseType, error) {
	return parseEnum[ChargingProfileResponseType](
		input, "ChargingProfileResponseType",
		"Charging Profiles, ChargingProfileResponseType",
	)
}
