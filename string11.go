package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String11)(nil)

// string11Max is the maximum length of a String11, in characters.
const string11Max = 11

// String11 is the OCPI 2.3.0 type string(11): case-sensitive text of at most
// 11 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String11 struct{ value string }

// NewString11 creates a [String11]. See [String] for the rules.
func NewString11(value string) (String11, error) {
	checked, err := stringOf(string11Max).check(value)

	return String11{value: checked}, err
}

// Value returns the text.
func (s String11) Value() string { return s.value }

// String returns the text.
func (s String11) String() string { return s.value }
