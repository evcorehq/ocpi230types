package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString48)(nil)

// ciString48Max is the maximum length of a CiString48, in characters.
const ciString48Max = 48

// CiString48 is the OCPI 2.3.0 type CiString(48): case-insensitive text of at
// most 48 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString48 struct{ value string }

// NewCiString48 creates a [CiString48]. See [CiString] for the rules.
func NewCiString48(value string) (CiString48, error) {
	checked, err := ciStringOf(ciString48Max).check(value)

	return CiString48{value: checked}, err
}

// Value returns the text.
func (s CiString48) Value() string { return s.value }

// String returns the text.
func (s CiString48) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString48) Equal(other CiString48) bool {
	return strings.EqualFold(s.value, other.value)
}
