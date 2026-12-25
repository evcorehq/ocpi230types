package ocpi230types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var (
	_ fmt.Stringer = (*CiString)(nil)
	_ fmt.Stringer = (*CiString2)(nil)
	_ fmt.Stringer = (*CiString3)(nil)
	_ fmt.Stringer = (*CiString4)(nil)
	_ fmt.Stringer = (*CiString5)(nil)
)

// The maximum lengths, in characters.
const (
	ciString2Max = 2
	ciString3Max = 3
	ciString4Max = 4
	ciString5Max = 5
)

// ciStringOf returns the type CiString(limit).
func ciStringOf(limit int) textType {
	return textType{
		name: "CiString", limit: limit, allowed: isPrintableASCII,
		rule: "only printable ASCII is allowed",
	}
}

// isPrintableASCII reports whether every byte of value is a printable ASCII
// character, the space included.
func isPrintableASCII(value string) bool {
	return !strings.ContainsFunc(value, func(char rune) bool {
		return char < ' ' || char > '~'
	})
}

// CiString is the OCPI 2.3.0 type CiString: case-insensitive text, for a field
// whose length the spec does not limit. [CiString2] to [CiString5] add a
// maximum length.
//
// The rules of all these types:
//   - At most the given number of characters.
//   - Only printable ASCII: "Case Insensitive String. Only printable ASCII
//     allowed."
//   - "#NA" is valid for every length. It stands for a required value that
//     cannot be filled (Transport and format, No data available).
//
// Empty text is valid, because the spec states no minimum length.
//
// The text keeps its case. Compare two values with Equal: the == operator and
// a map key do not ignore case.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString struct{ value string }

// NewCiString creates a [CiString]. It returns an error that joins one
// [*ValidationError] for each broken rule. Each one wraps [ErrInvalidValue].
func NewCiString(value string) (CiString, error) {
	checked, err := ciStringOf(noLimit).check(value)

	return CiString{value: checked}, err
}

// Value returns the text.
func (s CiString) Value() string { return s.value }

// String returns the text.
func (s CiString) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString) Equal(other CiString) bool {
	return strings.EqualFold(s.value, other.value)
}

// CiString2 is the OCPI 2.3.0 type CiString(2): case-insensitive text of
// at most 2 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString2 struct{ value string }

// NewCiString2 creates a [CiString2]. See [CiString] for the rules.
func NewCiString2(value string) (CiString2, error) {
	checked, err := ciStringOf(ciString2Max).check(value)

	return CiString2{value: checked}, err
}

// Value returns the text.
func (s CiString2) Value() string { return s.value }

// String returns the text.
func (s CiString2) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString2) Equal(other CiString2) bool {
	return strings.EqualFold(s.value, other.value)
}

// CiString3 is the OCPI 2.3.0 type CiString(3): case-insensitive text of
// at most 3 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString3 struct{ value string }

// NewCiString3 creates a [CiString3]. See [CiString] for the rules.
func NewCiString3(value string) (CiString3, error) {
	checked, err := ciStringOf(ciString3Max).check(value)

	return CiString3{value: checked}, err
}

// Value returns the text.
func (s CiString3) Value() string { return s.value }

// String returns the text.
func (s CiString3) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString3) Equal(other CiString3) bool {
	return strings.EqualFold(s.value, other.value)
}

// CiString4 is the OCPI 2.3.0 type CiString(4): case-insensitive text of
// at most 4 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString4 struct{ value string }

// NewCiString4 creates a [CiString4]. See [CiString] for the rules.
func NewCiString4(value string) (CiString4, error) {
	checked, err := ciStringOf(ciString4Max).check(value)

	return CiString4{value: checked}, err
}

// Value returns the text.
func (s CiString4) Value() string { return s.value }

// String returns the text.
func (s CiString4) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString4) Equal(other CiString4) bool {
	return strings.EqualFold(s.value, other.value)
}

// CiString5 is the OCPI 2.3.0 type CiString(5): case-insensitive text of
// at most 5 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, CiString.
type CiString5 struct{ value string }

// NewCiString5 creates a [CiString5]. See [CiString] for the rules.
func NewCiString5(value string) (CiString5, error) {
	checked, err := ciStringOf(ciString5Max).check(value)

	return CiString5{value: checked}, err
}

// Value returns the text.
func (s CiString5) Value() string { return s.value }

// String returns the text.
func (s CiString5) String() string { return s.value }

// Equal reports whether s and other are the same text, ignoring case.
func (s CiString5) Equal(other CiString5) bool {
	return strings.EqualFold(s.value, other.value)
}
