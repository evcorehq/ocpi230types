//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// result is the spec name of the field with the result of a request.
const result = "result"

func TestChargingProfileResponse(t *testing.T) {
	t.Parallel()

	const seconds = 30

	fields := ocpi230types.ChargingProfileResponseFields{
		Result:  "UNKNOWN",
		Timeout: seconds,
	}

	_, err := ocpi230types.NewChargingProfileResponse(fields)
	checkErrors(t, err, result)

	fields.Result = ocpi230types.ChargingProfileResponseTypeTooOften
	checkString(t, create(t, ocpi230types.NewChargingProfileResponse, fields),
		"ChargingProfileResponse{result: TOO_OFTEN, timeout: 30}")
}

func TestChargingProfileResults(t *testing.T) {
	t.Parallel()

	var (
		fields ocpi230types.ChargingProfileResultFields
		clears ocpi230types.ClearProfileResultFields
	)

	_, err := ocpi230types.NewChargingProfileResult(fields)
	checkErrors(t, err, result+empty)

	_, err = ocpi230types.NewClearProfileResult(clears)
	checkErrors(t, err, result+empty)

	fields.Result = ocpi230types.ChargingProfileResultTypeAccepted
	clears.Result = ocpi230types.ChargingProfileResultTypeUnknown

	checkString(t, create(t, ocpi230types.NewChargingProfileResult, fields),
		"ChargingProfileResult{result: ACCEPTED}")
	checkString(t, create(t, ocpi230types.NewClearProfileResult, clears),
		"ClearProfileResult{result: UNKNOWN}")
}
