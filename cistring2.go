package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString2)(nil)

// ciString2Max is the maximum length of a CiString2, in characters.
const ciString2Max = 2

// CiString2 is the OCPI 2.3.0 type CiString(2): case-insensitive text of at
// most 2 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString2 struct{ value string }

// NewCiString2 creates a [CiString2]. See [CiString] for the rules.
func NewCiString2(value string) (CiString2, error) {
	checked, err := ciStringOf(ciString2Max).check(value)

	return CiString2{value: checked}, err
}

// Value returns the text.
func (s CiString2) Value() string { return s.value }

// String returns the text.
func (s CiString2) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString2) Equal(other CiString2) bool {
	return strings.EqualFold(s.value, other.value)
}
