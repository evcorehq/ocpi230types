package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfileResult)(nil)

// ChargingProfileResultFields holds the fields of a [ChargingProfileResult].
// Create each value with its own constructor.
type ChargingProfileResultFields struct {
	// Result is result, [ChargingProfileResultType], required: "The EVSE will
	// indicate if it was able to process the new/updated charging profile."
	Result ChargingProfileResultType
}

// ChargingProfileResult is the OCPI 2.3.0 class ChargingProfileResult: the
// result of a request to set a charging profile.
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ChargingProfileResult class.
type ChargingProfileResult struct {
	result ChargingProfileResultType
}

// NewChargingProfileResult creates a [ChargingProfileResult].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Result is empty.
//   - [ErrInvalidValue] if the spec does not list Result.
func NewChargingProfileResult(
	fields ChargingProfileResultFields,
) (ChargingProfileResult, error) {
	err := checkEnum(
		resultField, fields.Result, ParseChargingProfileResultType,
	)
	if err != nil {
		return ChargingProfileResult{}, err
	}

	return ChargingProfileResult{
		result: fields.Result,
	}, nil
}

// Result returns the field result.
func (c ChargingProfileResult) Result() ChargingProfileResultType {
	return c.result
}

// String returns the fields for debugging. The format may change; do not parse
// it.
func (c ChargingProfileResult) String() string {
	text := newClassText("ChargingProfileResult")
	text.add(resultField, c.result)

	return text.String()
}
