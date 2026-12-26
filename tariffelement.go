package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffElement)(nil)

// priceComponentsField is the spec name of the field with the components.
const priceComponentsField = "price_components"

// TariffElementFields holds the fields of a [TariffElement]. Create each value
// with its own constructor. A nil pointer leaves an optional field out.
type TariffElementFields struct {
	// PriceComponents is price_components, items of type [PriceComponent], a
	// list with at least one item: "List of Price Components that each
	// describe how a certain dimension is priced."
	PriceComponents []PriceComponent
	// Restrictions is restrictions, [TariffRestrictions], optional:
	// "Restrictions that describe under which circumstances the Price
	// Components of this Tariff Element apply."
	Restrictions *TariffRestrictions
}

// TariffElement is the OCPI 2.3.0 class TariffElement: "A Tariff Element is a
// group of Price Components that share a set of restrictions under which they
// apply."
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, TariffElement class.
type TariffElement struct {
	priceComponents []PriceComponent
	restrictions    *TariffRestrictions
}

// NewTariffElement creates a [TariffElement].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if PriceComponents is empty.
//   - [ErrInvalidValue] if Restrictions has a reservation, and the type of an
//     item of PriceComponents is neither FLAT nor TIME.
func NewTariffElement(fields TariffElementFields) (TariffElement, error) {
	err := errors.Join(
		checkNotEmpty(
			priceComponentsField, "PriceComponent", "Tariffs, TariffElement",
			len(fields.PriceComponents),
		),
		checkReservationCosts(&fields),
	)
	if err != nil {
		return TariffElement{}, err
	}

	return TariffElement{
		priceComponents: copyList(fields.PriceComponents),
		restrictions:    copyPointer(fields.Restrictions),
	}, nil
}

// checkReservationCosts returns an error for each Price Component that cannot
// describe the costs of a reservation.
func checkReservationCosts(fields *TariffElementFields) error {
	if fields.Restrictions == nil || fields.Restrictions.reservation == nil {
		return nil
	}

	var errs []error

	for i, component := range fields.PriceComponents {
		if component.kind != TariffDimensionTypeFlat &&
			component.kind != TariffDimensionTypeTime {
			errs = append(errs, inField(
				itemOf(priceComponentsField, i)+"."+typeField, refused(
					"TariffDimensionType", component.kind.String(),
					"A reservation can only have: FLAT and TIME "+
						"TariffDimensions", "Tariffs, TariffRestrictions",
				),
			))
		}
	}

	return errors.Join(errs...)
}

// PriceComponents returns a copy of the field price_components.
func (t TariffElement) PriceComponents() []PriceComponent {
	return copyList(t.priceComponents)
}

// Restrictions returns a copy of the field restrictions, or nil if it is
// absent.
func (t TariffElement) Restrictions() *TariffRestrictions {
	return copyPointer(t.restrictions)
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (t TariffElement) String() string {
	text := newClassText("TariffElement")
	text.addList(priceComponentsField, len(t.priceComponents))
	addOptional(text, "restrictions", t.restrictions)

	return text.String()
}
