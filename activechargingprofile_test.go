//go:build !functional && !integration

package ocpi230types_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestActiveChargingProfile(t *testing.T) {
	t.Parallel()

	profile := create(t, ocpi230types.NewChargingProfile, profileFields(t))
	active := create(t, ocpi230types.NewActiveChargingProfile,
		ocpi230types.ActiveChargingProfileFields{
			StartDateTime:   create(t, ocpi230types.NewDateTime, updated),
			ChargingProfile: profile,
		})

	checkString(t, active, "ActiveChargingProfile{start_date_time: "+updated+
		", charging_profile: "+profile.String()+"}")

	fields := ocpi230types.ActiveChargingProfileResultFields{
		Result:  "",
		Profile: &active,
	}

	_, err := ocpi230types.NewActiveChargingProfileResult(fields)
	checkErrors(t, err, result+empty)

	fields.Result = ocpi230types.ChargingProfileResultTypeAccepted
	checkString(t,
		create(t, ocpi230types.NewActiveChargingProfileResult, fields),
		"ActiveChargingProfileResult{result: ACCEPTED, profile: "+
			active.String()+"}")
}

func TestSetChargingProfile(t *testing.T) {
	t.Parallel()

	profile := create(t, ocpi230types.NewChargingProfile, profileFields(t))

	request := create(t, ocpi230types.NewSetChargingProfile,
		ocpi230types.SetChargingProfileFields{
			ChargingProfile: profile,
			ResponseUrl:     create(t, ocpi230types.NewURL, resultURL),
		})

	checkString(t, request, fmt.Sprintf(
		"SetChargingProfile{charging_profile: %s, response_url: %s}",
		profile, resultURL,
	))
}
