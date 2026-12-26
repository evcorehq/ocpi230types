package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String45)(nil)

// string45Max is the maximum length of a String45, in characters.
const string45Max = 45

// String45 is the OCPI 2.3.0 type string(45): case-sensitive text of at most
// 45 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String45 struct{ value string }

// NewString45 creates a [String45]. See [String] for the rules.
func NewString45(value string) (String45, error) {
	checked, err := stringOf(string45Max).check(value)

	return String45{value: checked}, err
}

// Value returns the text.
func (s String45) Value() string { return s.value }

// String returns the text.
func (s String45) String() string { return s.value }
