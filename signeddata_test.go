//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestSignedData(t *testing.T) {
	t.Parallel()

	var fields ocpi230types.SignedDataFields

	fields.EncodingMethod = create(t, ocpi230types.NewCiString36, "OCMF")

	_, err := ocpi230types.NewSignedData(fields)
	checkErrors(t, err, "signed_values"+empty)

	value := create(t, ocpi230types.NewSignedValue,
		ocpi230types.SignedValueFields{
			Nature:     create(t, ocpi230types.NewCiString32, "End"),
			PlainData:  create(t, ocpi230types.NewString5000, "kWh 1"),
			SignedData: create(t, ocpi230types.NewString5000, "c2ln"),
		})
	fields.SignedValues = []ocpi230types.SignedValue{value}

	checkString(t, value,
		"SignedValue{nature: End, plain_data: kWh 1, signed_data: c2ln}")
	checkString(t, create(t, ocpi230types.NewSignedData, fields),
		"SignedData{encoding_method: OCMF, signed_values: [1 items]}")
}
