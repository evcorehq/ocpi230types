package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfilePeriod)(nil)

// ChargingProfilePeriodFields holds the fields of a [ChargingProfilePeriod].
// Create each value with its own constructor.
type ChargingProfilePeriodFields struct {
	// StartPeriod is start_period, int, required: "Start of the period, in
	// seconds from the start of profile. The value of StartPeriod also
	// defines the stop time of the previous period."
	StartPeriod int
	// Limit is limit, number, required: "Charging rate limit during the
	// profile period, in the applicable chargingRateUnit, for example in
	// Amperes (A) or Watts (W). Accepts at most one digit fraction (e.g.
	// 8.1)."
	Limit Number
}

// ChargingProfilePeriod is the OCPI 2.3.0 class ChargingProfilePeriod:
// "Charging profile period structure defines a time period in a charging
// profile"
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ChargingProfilePeriod class.
type ChargingProfilePeriod struct {
	startPeriod int
	limit       Number
}

// NewChargingProfilePeriod creates a [ChargingProfilePeriod].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrInvalidValue] if Limit has more than one decimal.
func NewChargingProfilePeriod(
	fields ChargingProfilePeriodFields,
) (ChargingProfilePeriod, error) {
	err := checkOneDecimal("limit", &fields.Limit)
	if err != nil {
		return ChargingProfilePeriod{}, err
	}

	return ChargingProfilePeriod{
		startPeriod: fields.StartPeriod,
		limit:       fields.Limit,
	}, nil
}

// chargingRateDecimals is the largest number of decimals of a charging rate.
const chargingRateDecimals = 1

// checkOneDecimal returns an error if a charging rate has more than one
// decimal.
func checkOneDecimal(field string, rate *Number) error {
	if rate == nil || rate.hasAtMostDecimals(chargingRateDecimals) {
		return nil
	}

	return inField(field, refused(
		numberType, rate.String(),
		"Accepts at most one digit fraction (e.g. 8.1)",
		"Charging Profiles, ChargingProfile",
	))
}

// StartPeriod returns the field start_period.
func (c ChargingProfilePeriod) StartPeriod() int { return c.startPeriod }

// Limit returns the field limit.
func (c ChargingProfilePeriod) Limit() Number { return c.limit }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (c ChargingProfilePeriod) String() string {
	text := newClassText("ChargingProfilePeriod")
	text.addInt("start_period", c.startPeriod)
	text.add("limit", c.limit)

	return text.String()
}
