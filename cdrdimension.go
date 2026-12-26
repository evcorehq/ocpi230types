package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CdrDimension)(nil)

// CdrDimensionFields holds the fields of a [CdrDimension]. Create each value
// with its own constructor.
type CdrDimensionFields struct {
	// Type is type, [CdrDimensionType], required: "Type of CDR dimension."
	Type CdrDimensionType
	// Volume is volume, number, required: "Volume of the dimension consumed,
	// measured according to the dimension type."
	Volume Number
}

// CdrDimension is the OCPI 2.3.0 class CdrDimension: the volume of one
// dimension in a Charging Period.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, CdrDimension class.
type CdrDimension struct {
	kind   CdrDimensionType
	volume Number
}

// NewCdrDimension creates a [CdrDimension].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Type is empty.
//   - [ErrInvalidValue] if the spec does not list Type.
//   - ErrInvalidValue if Type is STATE_OF_CHARGE and Volume is not between 0
//     and 100.
func NewCdrDimension(fields CdrDimensionFields) (CdrDimension, error) {
	err := errors.Join(
		checkEnum(typeField, fields.Type, ParseCdrDimensionType),
		checkStateOfCharge(&fields),
	)
	if err != nil {
		return CdrDimension{}, err
	}

	return CdrDimension{
		kind:   fields.Type,
		volume: fields.Volume,
	}, nil
}

// checkStateOfCharge checks the volume of a dimension that is a percentage.
func checkStateOfCharge(fields *CdrDimensionFields) error {
	if fields.Type != CdrDimensionTypeStateOfCharge {
		return nil
	}

	return checkPercentage(
		"volume", fields.Volume, "CDRs, CdrDimensionType",
	)
}

// Type returns the field type.
func (c CdrDimension) Type() CdrDimensionType { return c.kind }

// Volume returns the field volume.
func (c CdrDimension) Volume() Number { return c.volume }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (c CdrDimension) String() string {
	text := newClassText("CdrDimension")
	text.add(typeField, c.kind)
	text.add("volume", c.volume)

	return text.String()
}
