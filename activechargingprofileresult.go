package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ActiveChargingProfileResult)(nil)

// ActiveChargingProfileResultFields holds the fields of an
// [ActiveChargingProfileResult]. Create each value with its own constructor. A
// nil pointer leaves an optional field out.
type ActiveChargingProfileResultFields struct {
	// Result is result, [ChargingProfileResultType], required: "The EVSE will
	// indicate if it was able to process the request for the
	// ActiveChargingProfile".
	Result ChargingProfileResultType
	// Profile is profile, [ActiveChargingProfile], optional: "The requested
	// ActiveChargingProfile, if the result field is set to: ACCEPTED".
	Profile *ActiveChargingProfile
}

// ActiveChargingProfileResult is the OCPI 2.3.0 class
// ActiveChargingProfileResult: the result of a request for the active charging
// profile.
//
// The constructor does not check that Profile is set if, and only if, Result
// is ACCEPTED, because the spec does not state it as a requirement.
//
// Do not compare two ActiveChargingProfileResult values with ==, because an
// optional field is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ActiveChargingProfileResult
// class.
type ActiveChargingProfileResult struct {
	result  ChargingProfileResultType
	profile *ActiveChargingProfile
}

// NewActiveChargingProfileResult creates an [ActiveChargingProfileResult].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Result is empty.
//   - [ErrInvalidValue] if the spec does not list Result.
func NewActiveChargingProfileResult(
	fields ActiveChargingProfileResultFields,
) (ActiveChargingProfileResult, error) {
	err := checkEnum(
		resultField, fields.Result, ParseChargingProfileResultType,
	)
	if err != nil {
		return ActiveChargingProfileResult{}, err
	}

	return ActiveChargingProfileResult{
		result:  fields.Result,
		profile: copyPointer(fields.Profile),
	}, nil
}

// Result returns the field result.
func (a ActiveChargingProfileResult) Result() ChargingProfileResultType {
	return a.result
}

// Profile returns a copy of the field profile, or nil if it is absent.
func (a ActiveChargingProfileResult) Profile() *ActiveChargingProfile {
	return copyPointer(a.profile)
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (a ActiveChargingProfileResult) String() string {
	text := newClassText("ActiveChargingProfileResult")
	text.add(resultField, a.result)
	addOptional(text, "profile", a.profile)

	return text.String()
}
