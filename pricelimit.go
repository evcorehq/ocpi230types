package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*PriceLimit)(nil)

// PriceLimitFields holds the fields of a [PriceLimit]. Create each value with
// its own constructor. A nil pointer leaves an optional field out.
type PriceLimitFields struct {
	// BeforeTaxes is before_taxes, number, required: "Maximum or minimum cost
	// excluding taxes."
	BeforeTaxes Number
	// AfterTaxes is after_taxes, number, optional: "Maximum or minimum cost
	// including taxes."
	AfterTaxes *Number
}

// PriceLimit is the OCPI 2.3.0 class PriceLimit: the lowest or the highest
// cost of a session.
//
// Do not compare two PriceLimit values with ==, because an optional field is a
// pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, PriceLimit class.
type PriceLimit struct {
	beforeTaxes Number
	afterTaxes  *Number
}

// NewPriceLimit creates a [PriceLimit]. The spec states no rule between the
// fields, so the error is always nil.
func NewPriceLimit(fields PriceLimitFields) (PriceLimit, error) {
	return PriceLimit{
		beforeTaxes: fields.BeforeTaxes,
		afterTaxes:  copyPointer(fields.AfterTaxes),
	}, nil
}

// BeforeTaxes returns the field before_taxes.
func (p PriceLimit) BeforeTaxes() Number { return p.beforeTaxes }

// AfterTaxes returns a copy of the field after_taxes, or nil if it is absent.
func (p PriceLimit) AfterTaxes() *Number { return copyPointer(p.afterTaxes) }

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (p PriceLimit) String() string {
	text := newClassText("PriceLimit")
	text.add("before_taxes", p.beforeTaxes)
	addOptional(text, "after_taxes", p.afterTaxes)

	return text.String()
}
