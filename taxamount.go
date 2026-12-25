package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*TaxAmount)(nil)

// TaxAmountFields holds the fields of a [TaxAmount]. Create each value with its
// own constructor. A nil pointer leaves an optional field out.
type TaxAmountFields struct {
	// Name is name, string, required: "A description of the tax. In countries
	// where a tax name is required like Canada this can be something like
	// "QST"." The spec gives no maximum length.
	Name String
	// AccountNumber is account_number, string, optional: "Tax Account Number
	// of the business entity remitting these taxes." The spec gives no maximum
	// length.
	AccountNumber *String
	// Percentage is percentage, number, optional: "Tax percentage."
	Percentage *Number
	// Amount is amount, number, required: "The amount of money of this tax
	// that is due."
	Amount Number
}

// TaxAmount is the OCPI 2.3.0 class TaxAmount: one tax of a [Price].
//
// Do not compare two TaxAmount values with ==, because an optional field is a
// pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Types, TaxAmount class.
type TaxAmount struct {
	name          String
	accountNumber *String
	percentage    *Number
	amount        Number
}

// NewTaxAmount creates a [TaxAmount]. The spec states no rule between the
// fields, so the error is always nil.
func NewTaxAmount(fields TaxAmountFields) (TaxAmount, error) {
	return TaxAmount{
		name:          fields.Name,
		accountNumber: copyPointer(fields.AccountNumber),
		percentage:    copyPointer(fields.Percentage),
		amount:        fields.Amount,
	}, nil
}

// Name returns the field name.
func (t TaxAmount) Name() String { return t.name }

// AccountNumber returns a copy of the field account_number, or nil if it is
// absent.
func (t TaxAmount) AccountNumber() *String {
	return copyPointer(t.accountNumber)
}

// Percentage returns a copy of the field percentage, or nil if it is absent.
func (t TaxAmount) Percentage() *Number { return copyPointer(t.percentage) }

// Amount returns the field amount.
func (t TaxAmount) Amount() Number { return t.amount }

// String returns the fields that are set, for debugging. The format may change;
// do not parse it.
func (t TaxAmount) String() string {
	text := newClassText("TaxAmount")
	text.add("name", t.name)
	addOptional(text, "account_number", t.accountNumber)
	addOptional(text, "percentage", t.percentage)
	text.add("amount", t.amount)

	return text.String()
}
