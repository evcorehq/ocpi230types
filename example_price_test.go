//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpi230types"
)

func ExampleNewPrice() {
	amount, amountErr := ocpi230types.NewNumber("10.00")
	name, nameErr := ocpi230types.NewString("VAT")
	due, dueErr := ocpi230types.NewNumber("2.10")

	tax, taxErr := ocpi230types.NewTaxAmount(ocpi230types.TaxAmountFields{
		Name:          name,
		AccountNumber: nil,
		Percentage:    nil,
		Amount:        due,
	})

	price, priceErr := ocpi230types.NewPrice(ocpi230types.PriceFields{
		BeforeTaxes: amount,
		Taxes:       []ocpi230types.TaxAmount{tax},
	})

	fmt.Println(errors.Join(amountErr, nameErr, dueErr, taxErr, priceErr))
	fmt.Println(price)
	// Output:
	// <nil>
	// Price{before_taxes: 10, taxes: [1 items]}
}
