package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String16)(nil)

// string16Max is the maximum length of a String16, in characters.
const string16Max = 16

// String16 is the OCPI 2.3.0 type string(16): case-sensitive text of at most
// 16 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String16 struct{ value string }

// NewString16 creates a [String16]. See [String] for the rules.
func NewString16(value string) (String16, error) {
	checked, err := stringOf(string16Max).check(value)

	return String16{value: checked}, err
}

// Value returns the text.
func (s String16) Value() string { return s.value }

// String returns the text.
func (s String16) String() string { return s.value }
