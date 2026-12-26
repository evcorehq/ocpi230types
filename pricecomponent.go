package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*PriceComponent)(nil)

// PriceComponentFields holds the fields of a [PriceComponent]. Create each
// value with its own constructor. A nil pointer leaves an optional field out.
type PriceComponentFields struct {
	// Type is type, [TariffDimensionType], required: "The dimension that is
	// being priced".
	Type TariffDimensionType
	// Price is price, number, required: "Price per unit for this dimension.
	// This is including or excluding taxes according to the tax_included
	// field of the Tariff that this PriceComponent is contained in."
	Price Number
	// Vat is vat, number, optional: "Applicable VAT percentage for this
	// tariff dimension. If omitted, no VAT is applicable."
	Vat *Number
	// StepSize is step_size, int, required: "Minimum amount to be billed.
	// That is, the dimension will be billed in this step_size blocks." The
	// unit depends on Type: see [TariffDimensionType].
	StepSize int
}

// PriceComponent is the OCPI 2.3.0 class PriceComponent: "A Price Component
// describes how a certain amount of a certain dimension being consumed
// translates into an amount of money owed."
//
// Do not compare two PriceComponent values with ==, because an optional field
// is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, PriceComponent class.
type PriceComponent struct {
	kind     TariffDimensionType
	price    Number
	vat      *Number
	stepSize int
}

// NewPriceComponent creates a [PriceComponent].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Type is empty.
//   - [ErrInvalidValue] if the spec does not list Type.
func NewPriceComponent(fields PriceComponentFields) (PriceComponent, error) {
	err := checkEnum(typeField, fields.Type, ParseTariffDimensionType)
	if err != nil {
		return PriceComponent{}, err
	}

	return PriceComponent{
		kind:     fields.Type,
		price:    fields.Price,
		vat:      copyPointer(fields.Vat),
		stepSize: fields.StepSize,
	}, nil
}

// Type returns the field type.
func (p PriceComponent) Type() TariffDimensionType { return p.kind }

// Price returns the field price.
func (p PriceComponent) Price() Number { return p.price }

// Vat returns a copy of the field vat, or nil if it is absent.
func (p PriceComponent) Vat() *Number { return copyPointer(p.vat) }

// StepSize returns the field step_size.
func (p PriceComponent) StepSize() int { return p.stepSize }

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (p PriceComponent) String() string {
	text := newClassText("PriceComponent")
	text.add(typeField, p.kind)
	text.add("price", p.price)
	addOptional(text, "vat", p.vat)
	text.addInt("step_size", p.stepSize)

	return text.String()
}
