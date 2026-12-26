package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = AuthMethod("")

// AuthMethod is the OCPI 2.3.0 enum AuthMethod: how a driver was authorized.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, AuthMethod enum.
type AuthMethod string

// The values of [AuthMethod], as OCPI 2.3.0 Edition 2 lists them in CDRs,
// AuthMethod enum.
const (
	// AuthMethodAuthRequest is "AUTH_REQUEST": "Authentication request has
	// been sent to the eMSP."
	AuthMethodAuthRequest AuthMethod = "AUTH_REQUEST"
	// AuthMethodCommand is "COMMAND": "Command like StartSession".
	AuthMethodCommand AuthMethod = "COMMAND"
	// AuthMethodWhitelist is "WHITELIST": "Whitelist used for authentication,
	// no request to the eMSP has been performed."
	AuthMethodWhitelist AuthMethod = "WHITELIST"
)

// IsValid reports whether the spec lists the value.
func (a AuthMethod) IsValid() bool {
	switch a {
	case AuthMethodAuthRequest, AuthMethodCommand, AuthMethodWhitelist:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (a AuthMethod) String() string { return string(a) }

// ParseAuthMethod returns the [AuthMethod] whose value is exactly input. The
// match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseAuthMethod(input string) (AuthMethod, error) {
	return parseEnum[AuthMethod](
		input, "AuthMethod", "CDRs, AuthMethod",
	)
}
