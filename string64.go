package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String64)(nil)

// string64Max is the maximum length of a String64, in characters.
const string64Max = 64

// String64 is the OCPI 2.3.0 type string(64): case-sensitive text of at most
// 64 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String64 struct{ value string }

// NewString64 creates a [String64]. See [String] for the rules.
func NewString64(value string) (String64, error) {
	checked, err := stringOf(string64Max).check(value)

	return String64{value: checked}, err
}

// Value returns the text.
func (s String64) Value() string { return s.value }

// String returns the text.
func (s String64) String() string { return s.value }
