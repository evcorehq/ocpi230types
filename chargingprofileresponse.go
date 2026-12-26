package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfileResponse)(nil)

// ChargingProfileResponseFields holds the fields of a
// [ChargingProfileResponse]. Create each value with its own constructor.
type ChargingProfileResponseFields struct {
	// Result is result, [ChargingProfileResponseType], required: "Response
	// from the CPO on the ChargingProfile request."
	Result ChargingProfileResponseType
	// Timeout is timeout, int, required: "Timeout for this ChargingProfile
	// request in seconds. When the Result is not received within this
	// timeout, the eMSP can assume that the message might never be sent."
	Timeout int
}

// ChargingProfileResponse is the OCPI 2.3.0 class ChargingProfileResponse: the
// answer of a CPO to a request about a charging profile.
//
// Spec: OCPI 2.3.0 Edition 2, Charging Profiles, ChargingProfileResponse
// class.
type ChargingProfileResponse struct {
	result  ChargingProfileResponseType
	timeout int
}

// NewChargingProfileResponse creates a [ChargingProfileResponse].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Result is empty.
//   - [ErrInvalidValue] if the spec does not list Result.
func NewChargingProfileResponse(
	fields ChargingProfileResponseFields,
) (ChargingProfileResponse, error) {
	err := checkEnum(
		resultField, fields.Result, ParseChargingProfileResponseType,
	)
	if err != nil {
		return ChargingProfileResponse{}, err
	}

	return ChargingProfileResponse{
		result:  fields.Result,
		timeout: fields.Timeout,
	}, nil
}

// Result returns the field result.
func (c ChargingProfileResponse) Result() ChargingProfileResponseType {
	return c.result
}

// Timeout returns the field timeout.
func (c ChargingProfileResponse) Timeout() int { return c.timeout }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (c ChargingProfileResponse) String() string {
	text := newClassText("ChargingProfileResponse")
	text.add(resultField, c.result)
	text.addInt("timeout", c.timeout)

	return text.String()
}
