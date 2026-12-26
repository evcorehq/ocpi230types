package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String5000)(nil)

// string5000Max is the maximum length of a String5000, in characters.
const string5000Max = 5000

// String5000 is the OCPI 2.3.0 type string(5000): case-sensitive text of at
// most 5000 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String5000 struct{ value string }

// NewString5000 creates a [String5000]. See [String] for the rules.
func NewString5000(value string) (String5000, error) {
	checked, err := stringOf(string5000Max).check(value)

	return String5000{value: checked}, err
}

// Value returns the text.
func (s String5000) Value() string { return s.value }

// String returns the text.
func (s String5000) String() string { return s.value }
