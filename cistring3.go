package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString3)(nil)

// ciString3Max is the maximum length of a CiString3, in characters.
const ciString3Max = 3

// CiString3 is the OCPI 2.3.0 type CiString(3): case-insensitive text of at
// most 3 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString3 struct{ value string }

// NewCiString3 creates a [CiString3]. See [CiString] for the rules.
func NewCiString3(value string) (CiString3, error) {
	checked, err := ciStringOf(ciString3Max).check(value)

	return CiString3{value: checked}, err
}

// Value returns the text.
func (s CiString3) Value() string { return s.value }

// String returns the text.
func (s CiString3) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString3) Equal(other CiString3) bool {
	return strings.EqualFold(s.value, other.value)
}
