package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String3)(nil)

// string3Max is the maximum length of a String3, in characters.
const string3Max = 3

// String3 is the OCPI 2.3.0 type string(3): case-sensitive text of at most 3
// characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String3 struct{ value string }

// NewString3 creates a [String3]. See [String] for the rules.
func NewString3(value string) (String3, error) {
	checked, err := stringOf(string3Max).check(value)

	return String3{value: checked}, err
}

// Value returns the text.
func (s String3) Value() string { return s.value }

// String returns the text.
func (s String3) String() string { return s.value }
