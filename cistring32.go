package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString32)(nil)

// ciString32Max is the maximum length of a CiString32, in characters.
const ciString32Max = 32

// CiString32 is the OCPI 2.3.0 type CiString(32): case-insensitive text of at
// most 32 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString32 struct{ value string }

// NewCiString32 creates a [CiString32]. See [CiString] for the rules.
func NewCiString32(value string) (CiString32, error) {
	checked, err := ciStringOf(ciString32Max).check(value)

	return CiString32{value: checked}, err
}

// Value returns the text.
func (s CiString32) Value() string { return s.value }

// String returns the text.
func (s CiString32) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString32) Equal(other CiString32) bool {
	return strings.EqualFold(s.value, other.value)
}
