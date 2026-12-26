package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*SignedValue)(nil)

// SignedValueFields holds the fields of a [SignedValue]. Create each value
// with its own constructor.
type SignedValueFields struct {
	// Nature is nature, CiString(32), required: "Nature of the value, in
	// other words, the event this value belongs to."
	Nature CiString32
	// PlainData is plain_data, string(5000), required: "The un-encoded string
	// of data. The format of the content depends on the EncodingMethod
	// field."
	PlainData String5000
	// SignedData is signed_data, string(5000), required: "Blob of signed
	// data, base64 encoded. The format of the content depends on the
	// EncodingMethod field."
	SignedData String5000
}

// SignedValue is the OCPI 2.3.0 class SignedValue: "This class contains the
// signed and the plain/unsigned data."
//
// The spec allows any Nature. It names Start, End and Intermediate.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, SignedValue class.
type SignedValue struct {
	nature     CiString32
	plainData  String5000
	signedData String5000
}

// NewSignedValue creates a [SignedValue]. The spec states no rule between the
// fields, so the error is always nil.
func NewSignedValue(fields SignedValueFields) (SignedValue, error) {
	return SignedValue{
		nature:     fields.Nature,
		plainData:  fields.PlainData,
		signedData: fields.SignedData,
	}, nil
}

// Nature returns the field nature.
func (s SignedValue) Nature() CiString32 { return s.nature }

// PlainData returns the field plain_data.
func (s SignedValue) PlainData() String5000 { return s.plainData }

// SignedData returns the field signed_data.
func (s SignedValue) SignedData() String5000 { return s.signedData }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (s SignedValue) String() string {
	text := newClassText("SignedValue")
	text.add("nature", s.nature)
	text.add("plain_data", s.plainData)
	text.add("signed_data", s.signedData)

	return text.String()
}
