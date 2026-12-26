package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String50)(nil)

// string50Max is the maximum length of a String50, in characters.
const string50Max = 50

// String50 is the OCPI 2.3.0 type string(50): case-sensitive text of at most
// 50 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String50 struct{ value string }

// NewString50 creates a [String50]. See [String] for the rules.
func NewString50(value string) (String50, error) {
	checked, err := stringOf(string50Max).check(value)

	return String50{value: checked}, err
}

// Value returns the text.
func (s String50) Value() string { return s.value }

// String returns the text.
func (s String50) String() string { return s.value }
