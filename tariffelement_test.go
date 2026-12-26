//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// priceComponent returns a Price Component of this dimension.
func priceComponent(
	t *testing.T, dimension ocpi230types.TariffDimensionType,
) ocpi230types.PriceComponent {
	t.Helper()

	const wattHour = 1

	return create(t, ocpi230types.NewPriceComponent,
		ocpi230types.PriceComponentFields{
			Type:     dimension,
			Price:    create(t, ocpi230types.NewNumber, "0.25"),
			Vat:      nil,
			StepSize: wattHour,
		})
}

func TestTariffElement(t *testing.T) {
	t.Parallel()

	component := priceComponent(t, ocpi230types.TariffDimensionTypeEnergy)
	element := create(t, ocpi230types.NewTariffElement,
		ocpi230types.TariffElementFields{
			PriceComponents: []ocpi230types.PriceComponent{component},
			Restrictions:    new(ocpi230types.TariffRestrictions),
		})

	checkString(t, component,
		"PriceComponent{type: ENERGY, price: 0.25, step_size: 1}")
	checkString(t, element, "TariffElement{price_components: [1 items], "+
		"restrictions: TariffRestrictions{}}")
}

func TestNewTariffElement_ChecksTheFields(t *testing.T) {
	t.Parallel()

	var (
		component    ocpi230types.PriceComponentFields
		restrictions ocpi230types.TariffRestrictionsFields
		fields       ocpi230types.TariffElementFields
	)

	_, err := ocpi230types.NewPriceComponent(component)
	checkErrors(t, err, "type"+empty)

	_, err = ocpi230types.NewTariffElement(fields)
	checkErrors(t, err, "price_components"+empty)

	// Only FLAT and TIME can describe the costs of a reservation.
	restrictions.Reservation = new(
		ocpi230types.ReservationRestrictionTypeReservation,
	)
	reservation := create(t, ocpi230types.NewTariffRestrictions, restrictions)
	fields.Restrictions = &reservation
	fields.PriceComponents = []ocpi230types.PriceComponent{
		priceComponent(t, ocpi230types.TariffDimensionTypeFlat),
		priceComponent(t, ocpi230types.TariffDimensionTypeEnergy),
		priceComponent(t, ocpi230types.TariffDimensionTypeTime),
		priceComponent(t, ocpi230types.TariffDimensionTypeParkingTime),
	}
	_, err = ocpi230types.NewTariffElement(fields)
	checkErrors(t, err, "price_components[1].type", "price_components[3].type")
}
