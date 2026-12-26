//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestChargingPeriod(t *testing.T) {
	t.Parallel()

	fields := ocpi230types.ChargingPeriodFields{
		StartDateTime: create(t, ocpi230types.NewDateTime, updated),
		Dimensions:    nil,
		TariffId:      nil,
	}

	_, err := ocpi230types.NewChargingPeriod(fields)
	checkErrors(t, err, "dimensions"+empty)

	dimension := create(t, ocpi230types.NewCdrDimension,
		ocpi230types.CdrDimensionFields{
			Type:   ocpi230types.CdrDimensionTypeStateOfCharge,
			Volume: create(t, ocpi230types.NewNumber, "100"),
		})
	tariff := create(t, ocpi230types.NewCiString36, "T1")
	fields.Dimensions = []ocpi230types.CdrDimension{dimension}
	fields.TariffId = &tariff

	checkString(t, dimension,
		"CdrDimension{type: STATE_OF_CHARGE, volume: 100}")
	checkString(t, create(t, ocpi230types.NewChargingPeriod, fields),
		"ChargingPeriod{start_date_time: "+updated+
			", dimensions: [1 items], tariff_id: T1}")
}

func TestNewCdrDimension_ChecksTheFields(t *testing.T) {
	t.Parallel()

	fields := ocpi230types.CdrDimensionFields{
		Type:   "HEAT",
		Volume: create(t, ocpi230types.NewNumber, "100.1"),
	}

	_, err := ocpi230types.NewCdrDimension(fields)
	checkErrors(t, err, "type")

	fields.Type = ocpi230types.CdrDimensionTypeEnergy
	create(t, ocpi230types.NewCdrDimension, fields)

	fields.Type = ocpi230types.CdrDimensionTypeStateOfCharge
	_, err = ocpi230types.NewCdrDimension(fields)
	checkErrors(t, err, "volume")
}

func TestCdrToken(t *testing.T) {
	t.Parallel()

	token := tokenFields(t)
	fields := ocpi230types.CdrTokenFields{
		CountryCode: token.CountryCode,
		PartyId:     token.PartyId,
		Uid:         token.Uid,
		Type:        "\n",
		ContractId:  token.ContractId,
	}

	_, err := ocpi230types.NewCdrToken(fields)
	checkErrors(t, err, "type")

	fields.Type = token.Type
	checkString(t, create(t, ocpi230types.NewCdrToken, fields),
		"CdrToken{country_code: DE, party_id: TNM, uid: 012345678, "+
			"type: RFID, contract_id: DE8ACC12}")
}
