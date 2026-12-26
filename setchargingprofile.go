package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*SetChargingProfile)(nil)

// SetChargingProfileFields holds the fields of a [SetChargingProfile]. Create
// each value with its own constructor.
type SetChargingProfileFields struct {
	// ChargingProfile is charging_profile, [ChargingProfile], required:
	// "Contains limits for the available power or current over time."
	ChargingProfile ChargingProfile
	// ResponseUrl is response_url, URL, required: "URL that the
	// ChargingProfileResult POST should be sent to."
	ResponseUrl URL
}

// SetChargingProfile is the OCPI 2.3.0 class SetChargingProfile: "Object set
// to a CPO to set a Charging Profile."
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, SetChargingProfile class.
type SetChargingProfile struct {
	chargingProfile ChargingProfile
	responseUrl     URL
}

// NewSetChargingProfile creates a [SetChargingProfile]. The spec states no
// rule between the fields, so the error is always nil.
func NewSetChargingProfile(
	fields SetChargingProfileFields,
) (SetChargingProfile, error) {
	return SetChargingProfile{
		chargingProfile: fields.ChargingProfile,
		responseUrl:     fields.ResponseUrl,
	}, nil
}

// ChargingProfile returns the field charging_profile.
func (s SetChargingProfile) ChargingProfile() ChargingProfile {
	return s.chargingProfile
}

// ResponseUrl returns the field response_url.
func (s SetChargingProfile) ResponseUrl() URL { return s.responseUrl }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (s SetChargingProfile) String() string {
	text := newClassText("SetChargingProfile")
	text.add("charging_profile", s.chargingProfile)
	text.add("response_url", s.responseUrl)

	return text.String()
}
