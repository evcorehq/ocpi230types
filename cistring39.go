package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString39)(nil)

// ciString39Max is the maximum length of a CiString39, in characters.
const ciString39Max = 39

// CiString39 is the OCPI 2.3.0 type CiString(39): case-insensitive text of at
// most 39 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString39 struct{ value string }

// NewCiString39 creates a [CiString39]. See [CiString] for the rules.
func NewCiString39(value string) (CiString39, error) {
	checked, err := ciStringOf(ciString39Max).check(value)

	return CiString39{value: checked}, err
}

// Value returns the text.
func (s CiString39) Value() string { return s.value }

// String returns the text.
func (s CiString39) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString39) Equal(other CiString39) bool {
	return strings.EqualFold(s.value, other.value)
}
