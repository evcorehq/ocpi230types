//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// resultURL is the response_url of the commands in the tests.
const resultURL = "https://example.com/result/1"

func TestReserveNow(t *testing.T) {
	t.Parallel()

	var fields ocpi230types.ReserveNowFields

	fields.ResponseUrl = create(t, ocpi230types.NewURL, resultURL)
	fields.Token = create(t, ocpi230types.NewToken, tokenFields(t))
	fields.ExpiryDate = create(t, ocpi230types.NewDateTime, updated)
	fields.ReservationId = create(t, ocpi230types.NewCiString36, "R1")
	fields.LocationId = create(t, ocpi230types.NewCiString36, "LOC1")

	checkString(t, create(t, ocpi230types.NewReserveNow, fields),
		"ReserveNow{response_url: "+resultURL+", token: "+
			fields.Token.String()+", expiry_date: "+updated+
			", reservation_id: R1, location_id: LOC1}")
}

func TestStartSession(t *testing.T) {
	t.Parallel()

	var fields ocpi230types.StartSessionFields

	connector := create(t, ocpi230types.NewCiString36, "1")
	fields.ResponseUrl = create(t, ocpi230types.NewURL, resultURL)
	fields.Token = create(t, ocpi230types.NewToken, tokenFields(t))
	fields.LocationId = create(t, ocpi230types.NewCiString36, "LOC1")

	checkString(t, create(t, ocpi230types.NewStartSession, fields),
		"StartSession{response_url: "+resultURL+", token: "+
			fields.Token.String()+", location_id: LOC1}")

	fields.ConnectorId = &connector

	_, err := ocpi230types.NewStartSession(fields)
	checkErrors(t, err, "evse_uid"+empty)

	fields.EvseUid = &connector
	create(t, ocpi230types.NewStartSession, fields)
}
