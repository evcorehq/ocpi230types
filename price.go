package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*Price)(nil)

// PriceFields holds the fields of a [Price]. Create each value with its own
// constructor.
type PriceFields struct {
	// BeforeTaxes is before_taxes, number, required: "Price/Cost excluding
	// taxes."
	BeforeTaxes Number
	// Taxes is taxes, a list of [TaxAmount] that can be empty: "All taxes that
	// are applicable to this price and relevant to the receiver of the Session
	// or CDR."
	Taxes []TaxAmount
}

// Price is the OCPI 2.3.0 class Price: an amount of money without its taxes,
// and the taxes. The currency is a field of the object that holds the Price.
//
// Spec: OCPI 2.3.0 Edition 2, Types, Price class.
type Price struct {
	beforeTaxes Number
	taxes       []TaxAmount
}

// NewPrice creates a [Price]. The spec states no rule between the fields, so
// the error is always nil.
func NewPrice(fields PriceFields) (Price, error) {
	return Price{
		beforeTaxes: fields.BeforeTaxes,
		taxes:       copyList(fields.Taxes),
	}, nil
}

// BeforeTaxes returns the field before_taxes.
func (p Price) BeforeTaxes() Number { return p.beforeTaxes }

// Taxes returns a copy of the field taxes, or nil if the list is empty.
func (p Price) Taxes() []TaxAmount { return copyList(p.taxes) }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (p Price) String() string {
	text := newClassText("Price")
	text.add("before_taxes", p.beforeTaxes)
	text.addList("taxes", len(p.taxes))

	return text.String()
}
