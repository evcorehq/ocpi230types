package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AllowedType("")

// AllowedType is the OCPI 2.3.0 enum AllowedType: the answer to a request to
// authorize a Token.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, AllowedType enum.
type AllowedType string

// The values of [AllowedType], as OCPI 2.3.0 Edition 2 lists them in Tokens,
// AllowedType enum.
const (
	// AllowedTypeAllowed is "ALLOWED": "This Token is allowed to charge (at
	// this location)."
	AllowedTypeAllowed AllowedType = "ALLOWED"
	// AllowedTypeBlocked is "BLOCKED": "This Token is blocked."
	AllowedTypeBlocked AllowedType = "BLOCKED"
	// AllowedTypeExpired is "EXPIRED": "This Token has expired."
	AllowedTypeExpired AllowedType = "EXPIRED"
	// AllowedTypeNoCredit is "NO_CREDIT": "This Token belongs to an account
	// that has not enough credits to charge (at the given location)."
	AllowedTypeNoCredit AllowedType = "NO_CREDIT"
	// AllowedTypeNotAllowed is "NOT_ALLOWED": "Token is valid, but is not
	// allowed to charge at the given location."
	AllowedTypeNotAllowed AllowedType = "NOT_ALLOWED"
)

// IsValid reports whether the spec lists the value.
func (a AllowedType) IsValid() bool {
	switch a {
	case AllowedTypeAllowed, AllowedTypeBlocked, AllowedTypeExpired,
		AllowedTypeNoCredit, AllowedTypeNotAllowed:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (a AllowedType) String() string { return string(a) }

// ParseAllowedType returns the [AllowedType] whose value is exactly input. The
// match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseAllowedType(input string) (AllowedType, error) {
	return parseEnum[AllowedType](
		input, "AllowedType", "Tokens, AllowedType",
	)
}
