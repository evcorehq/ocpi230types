//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// profileFields returns the fields of a ChargingProfile with one period.
func profileFields(t *testing.T) ocpi230types.ChargingProfileFields {
	t.Helper()

	const start = 60

	var fields ocpi230types.ChargingProfileFields

	fields.ChargingRateUnit = ocpi230types.ChargingRateUnitW
	fields.ChargingProfilePeriod = []ocpi230types.ChargingProfilePeriod{
		create(t, ocpi230types.NewChargingProfilePeriod,
			ocpi230types.ChargingProfilePeriodFields{
				StartPeriod: start,
				Limit:       create(t, ocpi230types.NewNumber, "8.10"),
			}),
	}

	return fields
}

func TestChargingProfile(t *testing.T) {
	t.Parallel()

	fields := profileFields(t)
	profile := create(t, ocpi230types.NewChargingProfile, fields)

	checkString(t, profile.ChargingProfilePeriod()[first],
		"ChargingProfilePeriod{start_period: 60, limit: 8.1}")
	checkString(t, profile, "ChargingProfile{charging_rate_unit: W, "+
		"charging_profile_period: [1 items]}")
}

func TestNewChargingProfile_ChecksTheFields(t *testing.T) {
	t.Parallel()

	var period ocpi230types.ChargingProfilePeriodFields

	rate := create(t, ocpi230types.NewNumber, "8.15")
	period.Limit = rate

	_, err := ocpi230types.NewChargingProfilePeriod(period)
	checkErrors(t, err, "limit")

	fields := profileFields(t)
	fields.ChargingRateUnit, fields.MinChargingRate = "kW", &rate

	_, err = ocpi230types.NewChargingProfile(fields)
	checkErrors(t, err, "charging_rate_unit", "min_charging_rate")
}
