package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = Role("")

// Role is the OCPI 2.3.0 enum Role: the role of a party.
//
// A Hub has no role of its own. OCPI 2.3.0 names it in the hub_party_id field
// of the Credentials object.
//
// Spec: OCPI 2.3.0 Edition 2, Types, Role enum.
type Role string

// The values of [Role], as OCPI 2.3.0 Edition 2 lists them in Types, Role
// enum.
const (
	// RoleCPO is "CPO": "Charge Point Operator Role."
	RoleCPO Role = "CPO"
	// RoleEMSP is "EMSP": "eMobility Service Provider Role."
	RoleEMSP Role = "EMSP"
	// RoleNAP is "NAP": "National Access Point Role (national Database with
	// all Location information of a country)."
	RoleNAP Role = "NAP"
	// RoleNSP is "NSP": "Navigation Service Provider Role, role like an eMSP
	// (probably only interested in Location information)."
	RoleNSP Role = "NSP"
	// RoleOther is "OTHER": "Other role."
	RoleOther Role = "OTHER"
	// RoleSCSP is "SCSP": "Smart Charging Service Provider Role."
	RoleSCSP Role = "SCSP"
)

// IsValid reports whether the spec lists the value.
func (r Role) IsValid() bool {
	switch r {
	case RoleCPO, RoleEMSP, RoleNAP, RoleNSP, RoleOther, RoleSCSP:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r Role) String() string {
	return string(r)
}

// ParseRole returns the [Role] whose value is exactly input. The match is
// case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseRole(input string) (Role, error) {
	return parseEnum[Role](input, "Role", "Types, Role")
}
