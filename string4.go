package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String4)(nil)

// string4Max is the maximum length of a String4, in characters.
const string4Max = 4

// String4 is the OCPI 2.3.0 type string(4): case-sensitive text of at most 4
// characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String4 struct{ value string }

// NewString4 creates a [String4]. See [String] for the rules.
func NewString4(value string) (String4, error) {
	checked, err := stringOf(string4Max).check(value)

	return String4{value: checked}, err
}

// Value returns the text.
func (s String4) Value() string { return s.value }

// String returns the text.
func (s String4) String() string { return s.value }
