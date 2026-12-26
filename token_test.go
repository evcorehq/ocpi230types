//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// tokenFields returns the required fields of a Token.
func tokenFields(t *testing.T) ocpi230types.TokenFields {
	t.Helper()

	var fields ocpi230types.TokenFields

	fields.CountryCode = create(t, ocpi230types.NewCiString2, "DE")
	fields.PartyId = create(t, ocpi230types.NewCiString3, "TNM")
	fields.Uid = create(t, ocpi230types.NewCiString36, "012345678")
	fields.Type = ocpi230types.TokenTypeRFID
	fields.ContractId = create(t, ocpi230types.NewCiString36, "DE8ACC12")
	fields.Issuer = create(t, ocpi230types.NewString64, "TheNewMotion")
	fields.Valid = true
	fields.Whitelist = ocpi230types.WhitelistTypeAllowed
	fields.LastUpdated = create(t, ocpi230types.NewDateTime, updated)

	return fields
}

func TestToken(t *testing.T) {
	t.Parallel()

	fields := tokenFields(t)
	fields.DefaultProfileType = new(ocpi230types.ProfileTypeGreen)
	token := create(t, ocpi230types.NewToken, fields)

	checkString(t, token, "Token{country_code: DE, party_id: TNM, "+
		"uid: 012345678, type: RFID, contract_id: DE8ACC12, "+
		"issuer: TheNewMotion, valid: true, whitelist: ALLOWED, "+
		"default_profile_type: GREEN, last_updated: "+updated+"}")
}

func TestNewToken_ChecksTheEnums(t *testing.T) {
	t.Parallel()

	fields := tokenFields(t)
	fields.Type, fields.Whitelist = "\n", ""
	fields.DefaultProfileType = new(ocpi230types.ProfileType("SLOW"))

	_, err := ocpi230types.NewToken(fields)
	checkErrors(t, err, "type", "whitelist"+empty, "default_profile_type")
}

func TestAuthorizationInfo(t *testing.T) {
	t.Parallel()

	var (
		fields    ocpi230types.AuthorizationInfoFields
		reference ocpi230types.LocationReferencesFields
		contract  ocpi230types.EnergyContractFields
	)

	reference.LocationId = create(t, ocpi230types.NewCiString36, "LOC1")
	location := create(t, ocpi230types.NewLocationReferences, reference)
	contract.SupplierName = create(t, ocpi230types.NewString64, "Greenpeace")

	fields.Allowed = "MAYBE"
	fields.Token = create(t, ocpi230types.NewToken, tokenFields(t))
	fields.Location = &location

	_, err := ocpi230types.NewAuthorizationInfo(fields)
	checkErrors(t, err, "allowed")

	fields.Allowed = ocpi230types.AllowedTypeBlocked
	info := create(t, ocpi230types.NewAuthorizationInfo, fields)

	checkString(t, info, "AuthorizationInfo{allowed: BLOCKED, token: "+
		fields.Token.String()+", location: LocationReferences{"+
		"location_id: LOC1}}")
	checkString(t, create(t, ocpi230types.NewEnergyContract, contract),
		"EnergyContract{supplier_name: Greenpeace}")
}
