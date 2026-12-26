package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString25)(nil)

// ciString25Max is the maximum length of a CiString25, in characters.
const ciString25Max = 25

// CiString25 is the OCPI 2.3.0 type CiString(25): case-insensitive text of at
// most 25 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString25 struct{ value string }

// NewCiString25 creates a [CiString25]. See [CiString] for the rules.
func NewCiString25(value string) (CiString25, error) {
	checked, err := ciStringOf(ciString25Max).check(value)

	return CiString25{value: checked}, err
}

// Value returns the text.
func (s CiString25) Value() string { return s.value }

// String returns the text.
func (s CiString25) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString25) Equal(other CiString25) bool {
	return strings.EqualFold(s.value, other.value)
}
