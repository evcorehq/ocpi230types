package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String12)(nil)

// string12Max is the maximum length of a String12, in characters.
const string12Max = 12

// String12 is the OCPI 2.3.0 type string(12): case-sensitive text of at most
// 12 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String12 struct{ value string }

// NewString12 creates a [String12]. See [String] for the rules.
func NewString12(value string) (String12, error) {
	checked, err := stringOf(string12Max).check(value)

	return String12{value: checked}, err
}

// Value returns the text.
func (s String12) Value() string { return s.value }

// String returns the text.
func (s String12) String() string { return s.value }
