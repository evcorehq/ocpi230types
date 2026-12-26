package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ClearProfileResult)(nil)

// ClearProfileResultFields holds the fields of a [ClearProfileResult]. Create
// each value with its own constructor.
type ClearProfileResultFields struct {
	// Result is result, [ChargingProfileResultType], required: "The EVSE will
	// indicate if it was able to process the removal of the charging profile
	// (ClearChargingProfile)."
	Result ChargingProfileResultType
}

// ClearProfileResult is the OCPI 2.3.0 class ClearProfileResult: the result of
// a request to remove a charging profile.
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ClearProfileResult class.
type ClearProfileResult struct {
	result ChargingProfileResultType
}

// NewClearProfileResult creates a [ClearProfileResult].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Result is empty.
//   - [ErrInvalidValue] if the spec does not list Result.
func NewClearProfileResult(
	fields ClearProfileResultFields,
) (ClearProfileResult, error) {
	err := checkEnum(
		resultField, fields.Result, ParseChargingProfileResultType,
	)
	if err != nil {
		return ClearProfileResult{}, err
	}

	return ClearProfileResult{
		result: fields.Result,
	}, nil
}

// Result returns the field result.
func (c ClearProfileResult) Result() ChargingProfileResultType {
	return c.result
}

// String returns the fields for debugging. The format may change; do not parse
// it.
func (c ClearProfileResult) String() string {
	text := newClassText("ClearProfileResult")
	text.add(resultField, c.result)

	return text.String()
}
