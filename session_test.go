//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestSession(t *testing.T) {
	t.Parallel()

	var (
		token  ocpi230types.CdrTokenFields
		fields ocpi230types.SessionFields
	)

	owner := tokenFields(t)
	token.CountryCode, token.PartyId = owner.CountryCode, owner.PartyId
	token.Uid, token.Type = owner.Uid, owner.Type
	token.ContractId = owner.ContractId

	fields.CountryCode, fields.PartyId = owner.CountryCode, owner.PartyId
	fields.Id = create(t, ocpi230types.NewCiString36, "S1")
	fields.StartDateTime = owner.LastUpdated
	fields.Kwh = create(t, ocpi230types.NewNumber, "1.5")
	fields.CdrToken = create(t, ocpi230types.NewCdrToken, token)
	fields.LocationId = create(t, ocpi230types.NewCiString36, "LOC1")
	fields.EvseUid = create(t, ocpi230types.NewCiString36, noData)
	fields.ConnectorId = fields.EvseUid
	fields.Currency = create(t, ocpi230types.NewString3, "EUR")
	fields.Status = "DONE"
	fields.LastUpdated = owner.LastUpdated

	_, err := ocpi230types.NewSession(fields)
	checkErrors(t, err, "auth_method"+empty, "status")

	fields.AuthMethod = ocpi230types.AuthMethodCommand
	fields.Status = ocpi230types.SessionStatusReservation

	checkString(t, create(t, ocpi230types.NewSession, fields),
		"Session{country_code: DE, party_id: TNM, id: S1, "+
			"start_date_time: "+updated+", kwh: 1.5, cdr_token: "+
			fields.CdrToken.String()+", auth_method: COMMAND, "+
			"location_id: LOC1, evse_uid: #NA, connector_id: #NA, "+
			"currency: EUR, status: RESERVATION, last_updated: "+
			updated+"}")
}

func TestChargingPreferences(t *testing.T) {
	t.Parallel()

	var fields ocpi230types.ChargingPreferencesFields

	_, err := ocpi230types.NewChargingPreferences(fields)
	checkErrors(t, err, "profile_type"+empty)

	fields.ProfileType = ocpi230types.ProfileTypeCheap
	checkString(t, create(t, ocpi230types.NewChargingPreferences, fields),
		"ChargingPreferences{profile_type: CHEAP}")
}
