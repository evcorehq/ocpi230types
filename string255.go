package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String255)(nil)

// string255Max is the maximum length of a String255, in characters.
const string255Max = 255

// String255 is the OCPI 2.3.0 type string(255): case-sensitive text of at most
// 255 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String255 struct{ value string }

// NewString255 creates a [String255]. See [String] for the rules.
func NewString255(value string) (String255, error) {
	checked, err := stringOf(string255Max).check(value)

	return String255{value: checked}, err
}

// Value returns the text.
func (s String255) Value() string { return s.value }

// String returns the text.
func (s String255) String() string { return s.value }
