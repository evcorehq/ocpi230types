package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String5)(nil)

// string5Max is the maximum length of a String5, in characters.
const string5Max = 5

// String5 is the OCPI 2.3.0 type string(5): case-sensitive text of at most 5
// characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String5 struct{ value string }

// NewString5 creates a [String5]. See [String] for the rules.
func NewString5(value string) (String5, error) {
	checked, err := stringOf(string5Max).check(value)

	return String5{value: checked}, err
}

// Value returns the text.
func (s String5) Value() string { return s.value }

// String returns the text.
func (s String5) String() string { return s.value }
