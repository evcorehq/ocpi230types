package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String20)(nil)

// string20Max is the maximum length of a String20, in characters.
const string20Max = 20

// String20 is the OCPI 2.3.0 type string(20): case-sensitive text of at most
// 20 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String20 struct{ value string }

// NewString20 creates a [String20]. See [String] for the rules.
func NewString20(value string) (String20, error) {
	checked, err := stringOf(string20Max).check(value)

	return String20{value: checked}, err
}

// Value returns the text.
func (s String20) Value() string { return s.value }

// String returns the text.
func (s String20) String() string { return s.value }
