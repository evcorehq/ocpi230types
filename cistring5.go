package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString5)(nil)

// ciString5Max is the maximum length of a CiString5, in characters.
const ciString5Max = 5

// CiString5 is the OCPI 2.3.0 type CiString(5): case-insensitive text of at
// most 5 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString5 struct{ value string }

// NewCiString5 creates a [CiString5]. See [CiString] for the rules.
func NewCiString5(value string) (CiString5, error) {
	checked, err := ciStringOf(ciString5Max).check(value)

	return CiString5{value: checked}, err
}

// Value returns the text.
func (s CiString5) Value() string { return s.value }

// String returns the text.
func (s CiString5) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString5) Equal(other CiString5) bool {
	return strings.EqualFold(s.value, other.value)
}
