//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// tariffFields returns the required fields of a Tariff.
func tariffFields(t *testing.T) ocpi230types.TariffFields {
	t.Helper()

	var (
		fields  ocpi230types.TariffFields
		element ocpi230types.TariffElementFields
	)

	element.PriceComponents = []ocpi230types.PriceComponent{
		priceComponent(t, ocpi230types.TariffDimensionTypeEnergy),
	}
	fields.CountryCode = create(t, ocpi230types.NewCiString2, "DE")
	fields.PartyId = create(t, ocpi230types.NewCiString3, "ALL")
	fields.Id = create(t, ocpi230types.NewCiString36, "T1")
	fields.Currency = create(t, ocpi230types.NewString3, "EUR")
	fields.Elements = []ocpi230types.TariffElement{
		create(t, ocpi230types.NewTariffElement, element),
	}
	fields.TaxIncluded = ocpi230types.TaxIncludedNo
	fields.LastUpdated = create(t, ocpi230types.NewDateTime, updated)

	return fields
}

func TestTariff(t *testing.T) {
	t.Parallel()

	limit := create(t, ocpi230types.NewPriceLimit,
		ocpi230types.PriceLimitFields{
			BeforeTaxes: create(t, ocpi230types.NewNumber, "10"),
			AfterTaxes:  nil,
		})
	fields := tariffFields(t)
	fields.MaxPrice = &limit
	tariff := create(t, ocpi230types.NewTariff, fields)

	checkString(t, tariff, "Tariff{country_code: DE, party_id: ALL, id: T1, "+
		"currency: EUR, max_price: PriceLimit{before_taxes: 10}, "+
		"elements: [1 items], tax_included: NO, last_updated: "+updated+"}")
}

func TestNewTariff_ChecksTheFields(t *testing.T) {
	t.Parallel()

	fields := tariffFields(t)
	fields.Type = new(ocpi230types.TariffType("CHEAP"))
	fields.Elements, fields.TaxIncluded = nil, ""

	_, err := ocpi230types.NewTariff(fields)
	checkErrors(t, err, "type", "elements"+empty, "tax_included"+empty)
}
