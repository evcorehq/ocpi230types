package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CiString)(nil)

// ciStringOf returns the type CiString(limit).
func ciStringOf(limit int) textType {
	return textType{
		name: "CiString", limit: limit, allowed: isPrintableASCII,
		rule: "only printable ASCII is allowed",
	}
}

// isPrintableASCII reports whether every byte of value is a printable ASCII
// character, the space included.
func isPrintableASCII(value string) bool {
	return !strings.ContainsFunc(value, func(char rune) bool {
		return char < ' ' || char > '~'
	})
}

// CiString is the OCPI 2.3.0 type CiString: case-insensitive text, for a field
// whose length the spec does not limit. A type with a number in its name, such
// as [CiString3], adds a maximum length.
//
// The rules of all these types:
//   - At most the given number of characters.
//   - Only printable ASCII: "Case Insensitive String. Only printable ASCII
//     allowed."
//   - "#NA" is valid for every length. It stands for a required value that
//     cannot be filled (Transport and format, No data available).
//
// Empty text is valid, because the spec states no minimum length.
//
// The text keeps its case. Compare two values with Equal: the == operator and
// a map key do not ignore case.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString struct{ value string }

// NewCiString creates a [CiString]. It returns an error that joins one
// [*ValidationError] for each broken rule. Each one wraps [ErrInvalidValue].
func NewCiString(value string) (CiString, error) {
	checked, err := ciStringOf(noLimit).check(value)

	return CiString{value: checked}, err
}

// Value returns the text.
func (s CiString) Value() string { return s.value }

// String returns the text.
func (s CiString) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString) Equal(other CiString) bool {
	return strings.EqualFold(s.value, other.value)
}
