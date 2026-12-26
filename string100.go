package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String100)(nil)

// string100Max is the maximum length of a String100, in characters.
const string100Max = 100

// String100 is the OCPI 2.3.0 type string(100): case-sensitive text of at most
// 100 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String100 struct{ value string }

// NewString100 creates a [String100]. See [String] for the rules.
func NewString100(value string) (String100, error) {
	checked, err := stringOf(string100Max).check(value)

	return String100{value: checked}, err
}

// Value returns the text.
func (s String100) Value() string { return s.value }

// String returns the text.
func (s String100) String() string { return s.value }
