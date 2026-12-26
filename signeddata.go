package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*SignedData)(nil)

// SignedDataFields holds the fields of a [SignedData]. Create each value with
// its own constructor. A nil pointer leaves an optional field out.
type SignedDataFields struct {
	// EncodingMethod is encoding_method, CiString(36), required: "The name of
	// the encoding used in the SignedData field. This is the name given to
	// the encoding by a company or group of companies."
	EncodingMethod CiString36
	// EncodingMethodVersion is encoding_method_version, int, optional:
	// "Version of the EncodingMethod (when applicable)"
	EncodingMethodVersion *int
	// PublicKey is public_key, string(512), optional: "Public key used to
	// sign the data, base64 encoded."
	PublicKey *String512
	// SignedValues is signed_values, items of type [SignedValue], a list with
	// at least one item: "One or more signed values."
	SignedValues []SignedValue
	// Url is url, string(512), optional: "URL that can be shown to an EV
	// driver. This URL gives the EV driver the possibility to check the
	// signed data from a charging session."
	Url *String512
}

// SignedData is the OCPI 2.3.0 class SignedData: "This class contains all the
// information of the signed data. Which encoding method is used, if needed,
// the public key and a list of signed values."
//
// The constructor does not check the signature or the base64 encoding.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, SignedData class.
type SignedData struct {
	encodingMethod        CiString36
	encodingMethodVersion *int
	publicKey             *String512
	signedValues          []SignedValue
	url                   *String512
}

// NewSignedData creates a [SignedData].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if SignedValues is empty.
func NewSignedData(fields SignedDataFields) (SignedData, error) {
	err := checkNotEmpty(
		"signed_values", "SignedValue", "CDRs, SignedData",
		len(fields.SignedValues),
	)
	if err != nil {
		return SignedData{}, err
	}

	return SignedData{
		encodingMethod:        fields.EncodingMethod,
		encodingMethodVersion: copyPointer(fields.EncodingMethodVersion),
		publicKey:             copyPointer(fields.PublicKey),
		signedValues:          copyList(fields.SignedValues),
		url:                   copyPointer(fields.Url),
	}, nil
}

// EncodingMethod returns the field encoding_method.
func (s SignedData) EncodingMethod() CiString36 { return s.encodingMethod }

// EncodingMethodVersion returns a copy of the field encoding_method_version,
// or nil if it is absent.
func (s SignedData) EncodingMethodVersion() *int {
	return copyPointer(s.encodingMethodVersion)
}

// PublicKey returns a copy of the field public_key, or nil if it is absent.
func (s SignedData) PublicKey() *String512 { return copyPointer(s.publicKey) }

// SignedValues returns a copy of the field signed_values.
func (s SignedData) SignedValues() []SignedValue {
	return copyList(s.signedValues)
}

// Url returns a copy of the field url, or nil if it is absent.
func (s SignedData) Url() *String512 { return copyPointer(s.url) }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (s SignedData) String() string {
	text := newClassText("SignedData")
	text.add("encoding_method", s.encodingMethod)
	text.addOptionalInt("encoding_method_version", s.encodingMethodVersion)
	addOptional(text, "public_key", s.publicKey)
	text.addList("signed_values", len(s.signedValues))
	addOptional(text, "url", s.url)

	return text.String()
}
