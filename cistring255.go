package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString255)(nil)

// ciString255Max is the maximum length of a CiString255, in characters.
const ciString255Max = 255

// CiString255 is the OCPI 2.3.0 type CiString(255): case-insensitive text of
// at most 255 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString255 struct{ value string }

// NewCiString255 creates a [CiString255]. See [CiString] for the rules.
func NewCiString255(value string) (CiString255, error) {
	checked, err := ciStringOf(ciString255Max).check(value)

	return CiString255{value: checked}, err
}

// Value returns the text.
func (s CiString255) Value() string { return s.value }

// String returns the text.
func (s CiString255) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString255) Equal(other CiString255) bool {
	return strings.EqualFold(s.value, other.value)
}
