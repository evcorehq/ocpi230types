//go:build !functional && !integration

package ocpi230types_test

import (
	"fmt"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// create returns the value that constructor builds from input. It stops the
// test if the constructor refuses it.
//
//nolint:ireturn // Out is a concrete type, not an interface.
func create[In, Out any](
	t *testing.T, constructor func(In) (Out, error), input In,
) Out {
	t.Helper()

	value, err := constructor(input)
	if err != nil {
		t.Fatal(err)
	}

	return value
}

// checkString checks the debugging text of a class.
func checkString(t *testing.T, value fmt.Stringer, want string) {
	t.Helper()

	if got := value.String(); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestDisplayText(t *testing.T) {
	t.Parallel()

	fields := ocpi230types.DisplayTextFields{
		Language: create(t, ocpi230types.NewString2, "en"),
		Text:     create(t, ocpi230types.NewString512, "Free parking"),
	}

	text := create(t, ocpi230types.NewDisplayText, fields)
	if text.Language() != fields.Language || text.Text() != fields.Text {
		t.Errorf("got %v, want %v", text, fields)
	}

	checkString(t, text, "DisplayText{language: en, text: Free parking}")
}

func TestTaxAmount(t *testing.T) {
	t.Parallel()

	account := create(t, ocpi230types.NewString, "NL0001")
	percentage := create(t, ocpi230types.NewNumber, "21")
	fields := ocpi230types.TaxAmountFields{
		Name:          create(t, ocpi230types.NewString, "VAT"),
		AccountNumber: &account,
		Percentage:    &percentage,
		Amount:        create(t, ocpi230types.NewNumber, "0.42"),
	}
	tax := create(t, ocpi230types.NewTaxAmount, fields)

	if tax.Name() != fields.Name || *tax.AccountNumber() != account ||
		*tax.Percentage() != percentage || tax.Amount() != fields.Amount {
		t.Errorf("got %v, want %v", tax, fields)
	}

	const want = "TaxAmount{name: VAT, account_number: NL0001, " +
		"percentage: 21, amount: 0.42}"

	checkString(t, tax, want)

	// Nobody can change the class through a pointer.
	percentage = fields.Amount
	*tax.Percentage() = fields.Amount

	checkString(t, tax, want)
}

func TestPrice(t *testing.T) {
	t.Parallel()

	tax := create(t, ocpi230types.NewTaxAmount, ocpi230types.TaxAmountFields{
		Name:          create(t, ocpi230types.NewString, "GST"),
		AccountNumber: nil,
		Percentage:    nil,
		Amount:        create(t, ocpi230types.NewNumber, "1"),
	})
	if tax.AccountNumber() != nil || tax.Percentage() != nil {
		t.Errorf("got %v, want no optional field", tax)
	}

	taxes := []ocpi230types.TaxAmount{tax}
	price := create(t, ocpi230types.NewPrice, ocpi230types.PriceFields{
		BeforeTaxes: create(t, ocpi230types.NewNumber, "2.00"),
		Taxes:       taxes,
	})

	// Nobody can change the class through a list.
	clear(taxes)
	clear(price.Taxes())

	for _, got := range price.Taxes() {
		checkString(t, got, "TaxAmount{name: GST, amount: 1}")
	}

	checkString(t, price, "Price{before_taxes: 2, taxes: [1 items]}")
	checkString(t, price.BeforeTaxes(), "2")
}

func TestPrice_EmptyTaxesAreAbsent(t *testing.T) {
	t.Parallel()

	price := create(t, ocpi230types.NewPrice, ocpi230types.PriceFields{
		BeforeTaxes: create(t, ocpi230types.NewNumber, "2"),
		Taxes:       []ocpi230types.TaxAmount{},
	})
	if price.Taxes() != nil {
		t.Errorf("got %v, want nil", price.Taxes())
	}

	checkString(t, price, "Price{before_taxes: 2}")
}
