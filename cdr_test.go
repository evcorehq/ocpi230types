//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// chargingPeriod returns a period with a dimension of each of these types.
func chargingPeriod(
	t *testing.T, types ...ocpi230types.CdrDimensionType,
) ocpi230types.ChargingPeriod {
	t.Helper()

	fields := ocpi230types.ChargingPeriodFields{
		StartDateTime: create(t, ocpi230types.NewDateTime, updated),
		Dimensions:    make([]ocpi230types.CdrDimension, len(types)),
		TariffId:      nil,
	}

	for i, dimension := range types {
		fields.Dimensions[i] = create(t, ocpi230types.NewCdrDimension,
			ocpi230types.CdrDimensionFields{
				Type:   dimension,
				Volume: create(t, ocpi230types.NewNumber, "1"),
			})
	}

	return create(t, ocpi230types.NewChargingPeriod, fields)
}

// cdrFields returns the required fields of a CDR, apart from cdr_token.
func cdrFields(t *testing.T) ocpi230types.CDRFields {
	t.Helper()

	var fields ocpi230types.CDRFields

	location := locationFields(t)
	hours := create(t, ocpi230types.NewNumber, "1")

	fields.CountryCode, fields.PartyId = location.CountryCode, location.PartyId
	fields.Id = create(t, ocpi230types.NewCiString39, "C1")
	fields.StartDateTime = location.LastUpdated
	fields.EndDateTime = location.LastUpdated
	fields.AuthMethod = ocpi230types.AuthMethodWhitelist
	fields.CdrLocation = create(
		t, ocpi230types.NewCdrLocation, cdrLocationFields(t),
	)
	fields.Currency = create(t, ocpi230types.NewString3, "EUR")
	fields.ChargingPeriods = []ocpi230types.ChargingPeriod{
		chargingPeriod(t, ocpi230types.CdrDimensionTypeEnergy),
	}
	fields.TotalCost = create(t, ocpi230types.NewPrice,
		ocpi230types.PriceFields{BeforeTaxes: hours, Taxes: nil})
	fields.TotalEnergy, fields.TotalTime = hours, hours
	fields.LastUpdated = location.LastUpdated

	return fields
}

func TestCDR(t *testing.T) {
	t.Parallel()

	fields := cdrFields(t)

	checkString(t, create(t, ocpi230types.NewCDR, fields),
		"CDR{country_code: BE, party_id: BEC, id: C1, start_date_time: "+
			updated+", end_date_time: "+updated+", cdr_token: "+
			fields.CdrToken.String()+", auth_method: WHITELIST, "+
			"cdr_location: "+fields.CdrLocation.String()+", currency: EUR, "+
			"charging_periods: [1 items], total_cost: Price{before_taxes: 1}"+
			", total_energy: 1, total_time: 1, last_updated: "+updated+"}")
}

func TestNewCDR_ChecksTheFields(t *testing.T) {
	t.Parallel()

	fields := cdrFields(t)
	fields.AuthMethod, fields.ChargingPeriods = "", nil

	_, err := ocpi230types.NewCDR(fields)
	checkErrors(t, err, "auth_method"+empty, "charging_periods"+empty)
}
