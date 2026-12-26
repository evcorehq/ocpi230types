package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String2)(nil)

// string2Max is the maximum length of a String2, in characters.
const string2Max = 2

// String2 is the OCPI 2.3.0 type string(2): case-sensitive text of at most 2
// characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String2 struct{ value string }

// NewString2 creates a [String2]. See [String] for the rules.
func NewString2(value string) (String2, error) {
	checked, err := stringOf(string2Max).check(value)

	return String2{value: checked}, err
}

// Value returns the text.
func (s String2) Value() string { return s.value }

// String returns the text.
func (s String2) String() string { return s.value }
