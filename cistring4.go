package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString4)(nil)

// ciString4Max is the maximum length of a CiString4, in characters.
const ciString4Max = 4

// CiString4 is the OCPI 2.3.0 type CiString(4): case-insensitive text of at
// most 4 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString4 struct{ value string }

// NewCiString4 creates a [CiString4]. See [CiString] for the rules.
func NewCiString4(value string) (CiString4, error) {
	checked, err := ciStringOf(ciString4Max).check(value)

	return CiString4{value: checked}, err
}

// Value returns the text.
func (s CiString4) Value() string { return s.value }

// String returns the text.
func (s CiString4) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString4) Equal(other CiString4) bool {
	return strings.EqualFold(s.value, other.value)
}
