package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = WhitelistType("")

// WhitelistType is the OCPI 2.3.0 enum WhitelistType: "Defines when
// authorization of a Token by the CPO is allowed."
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, WhitelistType enum.
type WhitelistType string

// The values of [WhitelistType], as OCPI 2.3.0 Edition 2 lists them in Tokens,
// WhitelistType enum.
const (
	// WhitelistTypeAlways is "ALWAYS": "Token always has to be whitelisted,
	// realtime authorization is not possible/allowed. CPO shall always allow
	// any use of this Token."
	WhitelistTypeAlways WhitelistType = "ALWAYS"
	// WhitelistTypeAllowed is "ALLOWED": "It is allowed to whitelist the
	// token, realtime authorization is also allowed. The CPO may choose which
	// version of authorization to use."
	WhitelistTypeAllowed WhitelistType = "ALLOWED"
	// WhitelistTypeAllowedOffline is "ALLOWED_OFFLINE": "In normal situations
	// realtime authorization shall be used. But when the CPO cannot get a
	// response from the eMSP (communication between CPO and eMSP is offline),
	// the CPO shall allow this Token to be used."
	WhitelistTypeAllowedOffline WhitelistType = "ALLOWED_OFFLINE"
	// WhitelistTypeNever is "NEVER": "Whitelisting is forbidden, only
	// realtime authorization is allowed. CPO shall always send a realtime
	// authorization for any use of this Token to the eMSP."
	WhitelistTypeNever WhitelistType = "NEVER"
)

// IsValid reports whether the spec lists the value.
func (w WhitelistType) IsValid() bool {
	switch w {
	case WhitelistTypeAlways, WhitelistTypeAllowed,
		WhitelistTypeAllowedOffline, WhitelistTypeNever:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (w WhitelistType) String() string { return string(w) }

// ParseWhitelistType returns the [WhitelistType] whose value is exactly input.
// The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseWhitelistType(input string) (WhitelistType, error) {
	return parseEnum[WhitelistType](
		input, "WhitelistType", "Tokens, WhitelistType",
	)
}
