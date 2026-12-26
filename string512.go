package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String512)(nil)

// string512Max is the maximum length of a String512, in characters.
const string512Max = 512

// String512 is the OCPI 2.3.0 type string(512): case-sensitive text of at most
// 512 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String512 struct{ value string }

// NewString512 creates a [String512]. See [String] for the rules.
func NewString512(value string) (String512, error) {
	checked, err := stringOf(string512Max).check(value)

	return String512{value: checked}, err
}

// Value returns the text.
func (s String512) Value() string { return s.value }

// String returns the text.
func (s String512) String() string { return s.value }
