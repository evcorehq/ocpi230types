package ocpi230types

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Compile-time interface verification.
var (
	_ fmt.Stringer = (*String)(nil)
	_ fmt.Stringer = (*String2)(nil)
	_ fmt.Stringer = (*String64)(nil)
	_ fmt.Stringer = (*String100)(nil)
	_ fmt.Stringer = (*String512)(nil)
)

const (
	// noData is the value of a string field whose required value cannot be
	// filled (Transport and format, No data available). It is valid for every
	// length.
	noData = "#NA"
	// noLimit is the length of a type for which the spec gives no maximum.
	noLimit = 0
	// noItems is the length of an empty list.
	noItems = 0
)

// The maximum lengths, in characters.
const (
	string2Max   = 2
	string64Max  = 64
	string100Max = 100
	string512Max = 512
)

// textType describes one length of string or CiString.
type textType struct {
	// name is the spec name without its length: "string" or "CiString".
	name string
	// limit is the maximum number of characters, or noLimit.
	limit int
	// allowed reports whether the text holds only allowed characters.
	allowed func(value string) bool
	// rule is the rule that allowed checks.
	rule string
}

// stringOf returns the type string(limit).
func stringOf(limit int) textType {
	return textType{
		name: "string", limit: limit, allowed: isPrintableUTF8,
		rule: "only printable UTF-8 is allowed",
	}
}

// isPrintableUTF8 reports whether value is valid UTF-8 without control
// characters. The spec gives only control characters as examples of what is
// not printable, so no other character is refused.
func isPrintableUTF8(value string) bool {
	return utf8.ValidString(value) &&
		!strings.ContainsFunc(value, unicode.IsControl)
}

// check returns value if it follows the rules of the type. Otherwise it
// returns "" and an error that joins one [*ValidationError] for each broken
// rule.
func (t textType) check(value string) (string, error) {
	if value == noData {
		return value, nil
	}

	var errs []error

	if t.limit != noLimit && utf8.RuneCountInString(value) > t.limit {
		errs = append(errs, t.invalid(
			value, "at most "+strconv.Itoa(t.limit)+" characters are allowed",
		))
	}

	if !t.allowed(value) {
		errs = append(errs, t.invalid(value, t.rule))
	}

	if len(errs) != noItems {
		return "", errors.Join(errs...)
	}

	return value, nil
}

// invalid returns the error for a value that breaks rule.
func (t textType) invalid(value, rule string) error {
	specType := t.name
	if t.limit != noLimit {
		specType += "(" + strconv.Itoa(t.limit) + ")"
	}

	return &ValidationError{
		Field:   "",
		Type:    specType,
		Value:   value,
		Rule:    rule,
		Section: "Types, " + t.name,
		Err:     ErrInvalidValue,
	}
}

// String is the OCPI 2.3.0 type string: case-sensitive text, for a field whose
// length the spec does not limit. [String2] to [String512] add a maximum
// length.
//
// The rules of all these types:
//   - At most the given number of characters, counted as Unicode code points.
//   - Valid UTF-8 without control characters: "Only printable UTF-8 allowed.
//     (Non-printable characters like: Carriage returns, Tabs, Line breaks, etc
//     are not allowed)".
//   - "#NA" is valid for every length. It stands for a required value that
//     cannot be filled (Transport and format, No data available).
//
// Empty text is valid, because the spec states no minimum length.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String struct{ value string }

// NewString creates a [String]. It returns an error that joins one
// [*ValidationError] for each broken rule. Each one wraps [ErrInvalidValue].
func NewString(value string) (String, error) {
	checked, err := stringOf(noLimit).check(value)

	return String{value: checked}, err
}

// Value returns the text.
func (s String) Value() string { return s.value }

// String returns the text.
func (s String) String() string { return s.value }

// String2 is the OCPI 2.3.0 type string(2): case-sensitive text of at most
// 2 characters.
//
// Spec: OCPI 2.3.0 Edition 2, Types, string.
type String2 struct{ value string }

// NewString2 creates a [String2]. See [String] for the rules.
func NewString2(value string) (String2, error) {
	checked, err := stringOf(string2Max).check(value)

	return String2{value: checked}, err
}

// Value returns the text.
func (s String2) Value() string { return s.value }

// String returns the text.
func (s String2) String() string { return s.value }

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
