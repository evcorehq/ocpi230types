package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*AuthorizationInfo)(nil)

// AuthorizationInfoFields holds the fields of an [AuthorizationInfo]. Create
// each value with its own constructor. A nil pointer leaves an optional field
// out.
type AuthorizationInfoFields struct {
	// Allowed is allowed, [AllowedType], required: "Status of the Token, and
	// whether charging is allowed at the optionally given location."
	Allowed AllowedType
	// Token is token, [Token], required: "The complete Token object for which
	// this authorization was requested."
	Token Token
	// Location is location, [LocationReferences], optional: "Optional
	// reference to the location if it was included in the request, and if the
	// EV driver is allowed to charge at that location. Only the EVSEs the EV
	// driver is allowed to charge at are returned."
	Location *LocationReferences
	// AuthorizationReference is authorization_reference, CiString(36),
	// optional: "Reference to the authorization given by the eMSP, when
	// given, this reference will be provided in the relevant Session and/or
	// CDR."
	AuthorizationReference *CiString36
	// Info is info, [DisplayText], optional: "Optional display text,
	// additional information to the EV driver."
	Info *DisplayText
}

// AuthorizationInfo is the OCPI 2.3.0 class AuthorizationInfo: the answer of
// an eMSP to a request to authorize a Token.
//
// Do not compare two AuthorizationInfo values with ==, because an optional
// field is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, AuthorizationInfo class.
type AuthorizationInfo struct {
	allowed                AllowedType
	token                  Token
	location               *LocationReferences
	authorizationReference *CiString36
	info                   *DisplayText
}

// NewAuthorizationInfo creates an [AuthorizationInfo].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Allowed is empty.
//   - [ErrInvalidValue] if the spec does not list Allowed.
func NewAuthorizationInfo(
	fields AuthorizationInfoFields,
) (AuthorizationInfo, error) {
	err := checkEnum("allowed", fields.Allowed, ParseAllowedType)
	if err != nil {
		return AuthorizationInfo{}, err
	}

	return AuthorizationInfo{
		allowed:                fields.Allowed,
		token:                  fields.Token,
		location:               copyPointer(fields.Location),
		authorizationReference: copyPointer(fields.AuthorizationReference),
		info:                   copyPointer(fields.Info),
	}, nil
}

// Allowed returns the field allowed.
func (a AuthorizationInfo) Allowed() AllowedType { return a.allowed }

// Token returns the field token.
func (a AuthorizationInfo) Token() Token { return a.token }

// Location returns a copy of the field location, or nil if it is absent.
func (a AuthorizationInfo) Location() *LocationReferences {
	return copyPointer(a.location)
}

// AuthorizationReference returns a copy of the field authorization_reference,
// or nil if it is absent.
func (a AuthorizationInfo) AuthorizationReference() *CiString36 {
	return copyPointer(a.authorizationReference)
}

// Info returns a copy of the field info, or nil if it is absent.
func (a AuthorizationInfo) Info() *DisplayText { return copyPointer(a.info) }

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (a AuthorizationInfo) String() string {
	text := newClassText("AuthorizationInfo")
	text.add("allowed", a.allowed)
	text.add("token", a.token)
	addOptional(text, "location", a.location)
	addOptional(text, "authorization_reference", a.authorizationReference)
	addOptional(text, "info", a.info)

	return text.String()
}
