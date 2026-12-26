package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ActiveChargingProfile)(nil)

// ActiveChargingProfileFields holds the fields of an [ActiveChargingProfile].
// Create each value with its own constructor.
type ActiveChargingProfileFields struct {
	// StartDateTime is start_date_time, DateTime, required: "Date and time at
	// which the Charge Point has calculated this ActiveChargingProfile. All
	// time measurements within the profile are relative to this timestamp."
	StartDateTime DateTime
	// ChargingProfile is charging_profile, [ChargingProfile], required:
	// "Charging profile structure defines a list of charging periods."
	ChargingProfile ChargingProfile
}

// ActiveChargingProfile is the OCPI 2.3.0 class ActiveChargingProfile: the
// charging profile that a Charge Point has calculated.
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ActiveChargingProfile class.
type ActiveChargingProfile struct {
	startDateTime   DateTime
	chargingProfile ChargingProfile
}

// NewActiveChargingProfile creates an [ActiveChargingProfile]. The spec states
// no rule between the fields, so the error is always nil.
func NewActiveChargingProfile(
	fields ActiveChargingProfileFields,
) (ActiveChargingProfile, error) {
	return ActiveChargingProfile{
		startDateTime:   fields.StartDateTime,
		chargingProfile: fields.ChargingProfile,
	}, nil
}

// StartDateTime returns the field start_date_time.
func (a ActiveChargingProfile) StartDateTime() DateTime {
	return a.startDateTime
}

// ChargingProfile returns the field charging_profile.
func (a ActiveChargingProfile) ChargingProfile() ChargingProfile {
	return a.chargingProfile
}

// String returns the fields for debugging. The format may change; do not parse
// it.
func (a ActiveChargingProfile) String() string {
	text := newClassText("ActiveChargingProfile")
	text.add("start_date_time", a.startDateTime)
	text.add("charging_profile", a.chargingProfile)

	return text.String()
}
