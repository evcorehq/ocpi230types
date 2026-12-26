package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String10)(nil)

// string10Max is the maximum length of a String10, in characters.
const string10Max = 10

// String10 is the OCPI 2.3.0 type string(10): case-sensitive text of at most
// 10 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String10 struct{ value string }

// NewString10 creates a [String10]. See [String] for the rules.
func NewString10(value string) (String10, error) {
	checked, err := stringOf(string10Max).check(value)

	return String10{value: checked}, err
}

// Value returns the text.
func (s String10) Value() string { return s.value }

// String returns the text.
func (s String10) String() string { return s.value }
