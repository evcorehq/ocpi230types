package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString36)(nil)

// ciString36Max is the maximum length of a CiString36, in characters.
const ciString36Max = 36

// CiString36 is the OCPI 2.3.0 type CiString(36): case-insensitive text of at
// most 36 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString36 struct{ value string }

// NewCiString36 creates a [CiString36]. See [CiString] for the rules.
func NewCiString36(value string) (CiString36, error) {
	checked, err := ciStringOf(ciString36Max).check(value)

	return CiString36{value: checked}, err
}

// Value returns the text.
func (s CiString36) Value() string { return s.value }

// String returns the text.
func (s CiString36) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString36) Equal(other CiString36) bool {
	return strings.EqualFold(s.value, other.value)
}
