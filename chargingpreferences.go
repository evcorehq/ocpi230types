package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingPreferences)(nil)

// ChargingPreferencesFields holds the fields of a [ChargingPreferences].
// Create each value with its own constructor. A nil pointer leaves an optional
// field out.
type ChargingPreferencesFields struct {
	// ProfileType is profile_type, [ProfileType], required: "Type of Smart
	// Charging Profile selected by the driver."
	ProfileType ProfileType
	// DepartureTime is departure_time, DateTime, optional: "Expected
	// departure. The driver has given this Date/Time as expected departure
	// moment. It is only an estimation and not necessarily the Date/Time of
	// the actual departure."
	DepartureTime *DateTime
	// EnergyNeed is energy_need, number, optional: "Requested amount of
	// energy in kWh. The EV driver wants to have this amount of energy
	// charged."
	EnergyNeed *Number
	// DischargeAllowed is discharge_allowed, boolean, optional: "The driver
	// allows their EV to be discharged when needed, as long as the other
	// preferences are met. Default if omitted: false". An absent field stays
	// nil: the constructor does not fill in the default.
	DischargeAllowed *bool
}

// ChargingPreferences is the OCPI 2.3.0 class ChargingPreferences: "Contains
// the charging preferences of an EV driver."
//
// Do not compare two ChargingPreferences values with ==, because an optional
// field is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Sessions, ChargingPreferences class.
type ChargingPreferences struct {
	profileType      ProfileType
	departureTime    *DateTime
	energyNeed       *Number
	dischargeAllowed *bool
}

// NewChargingPreferences creates a [ChargingPreferences].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if ProfileType is empty.
//   - [ErrInvalidValue] if the spec does not list ProfileType.
func NewChargingPreferences(
	fields ChargingPreferencesFields,
) (ChargingPreferences, error) {
	err := checkEnum("profile_type", fields.ProfileType, ParseProfileType)
	if err != nil {
		return ChargingPreferences{}, err
	}

	return ChargingPreferences{
		profileType:      fields.ProfileType,
		departureTime:    copyPointer(fields.DepartureTime),
		energyNeed:       copyPointer(fields.EnergyNeed),
		dischargeAllowed: copyPointer(fields.DischargeAllowed),
	}, nil
}

// ProfileType returns the field profile_type.
func (c ChargingPreferences) ProfileType() ProfileType { return c.profileType }

// DepartureTime returns a copy of the field departure_time, or nil if it is
// absent.
func (c ChargingPreferences) DepartureTime() *DateTime {
	return copyPointer(c.departureTime)
}

// EnergyNeed returns a copy of the field energy_need, or nil if it is absent.
func (c ChargingPreferences) EnergyNeed() *Number {
	return copyPointer(c.energyNeed)
}

// DischargeAllowed returns a copy of the field discharge_allowed, or nil if it
// is absent.
func (c ChargingPreferences) DischargeAllowed() *bool {
	return copyPointer(c.dischargeAllowed)
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (c ChargingPreferences) String() string {
	text := newClassText("ChargingPreferences")
	text.add("profile_type", c.profileType)
	addOptional(text, "departure_time", c.departureTime)
	addOptional(text, "energy_need", c.energyNeed)
	text.addOptionalBool("discharge_allowed", c.dischargeAllowed)

	return text.String()
}
