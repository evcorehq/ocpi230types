package ocpi230types

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Number)(nil)

const (
	numberType    = "number"
	numberSection = "Types, number"
	// maxExponent is a limit of this package, so that a short text such as
	// 1e999999999 cannot use a lot of memory. Every float64 fits in it.
	maxExponent = 400
	// zero is the digit 0, and the text of the number 0.
	zero = "0"
	// decimalPoint separates the integer part from the fraction.
	decimalPoint = "."
	// minusSign starts a negative number.
	minusSign = "-"
	// exponentSign starts the exponent, in lower case.
	exponentSign = "e"
	// wholeNumber is the denominator of a number without a fraction.
	wholeNumber = 1
	// equalNumbers is what Cmp of math/big returns for two equal numbers.
	equalNumbers = 0
)

// numberShape matches a JSON number (RFC 8259, section 6).
var numberShape = regexp.MustCompile(
	`^-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?$`,
)

// Number is the OCPI 2.3.0 type number: "Numbers in OCPI are formatted as JSON
// numbers."
//
// Number keeps the exact decimal value and never a float64, because it holds
// money and energy: 0.1 stays 0.1. Two Number values are equal with == when
// they hold the same number, so 1, 1.0 and 1e0 are equal. The zero value is 0.
//
// The spec also says: "Unless mentioned otherwise, numbers use 4 decimals and
// a sufficiently large amount of digits." It does not say whether more
// decimals are refused, so Number accepts them and does not round.
//
// Spec: OCPI 2.3.0 Edition 2, Types, number.
type Number struct {
	// value is the text that String returns, or "" for the number 0.
	value string
}

// NewNumber creates a [Number] from the text of a JSON number, such as "0.25",
// "-3" or "1.5e3". Pass the text as it was received, so that no digit is lost.
// For a float64, use strconv.FormatFloat(value, 'f', -1, 64).
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if text is empty.
//   - [ErrInvalidValue] if text is not a JSON number. "+1", "01", ".5", "5."
//     and "NaN" are not.
//   - ErrInvalidValue if the exponent is not between -400 and 400. This is a
//     limit of this package, not of the spec.
func NewNumber(text string) (Number, error) {
	if !numberShape.MatchString(text) {
		return Number{}, refused(
			numberType, text, "the value must be a JSON number", numberSection,
		)
	}

	unsigned, negative := strings.CutPrefix(text, minusSign)
	digits, power, _ := strings.Cut(strings.ToLower(unsigned), exponentSign)

	exponent, ok := parseExponent(power)
	if !ok {
		return Number{}, refused(
			numberType, text,
			"the exponent must be between -400 and 400 (package limit)",
			numberSection,
		)
	}

	value := movePoint(digits, exponent)

	switch {
	case value == zero:
		value = ""
	case negative:
		value = minusSign + value
	default: // A positive number has no sign.
	}

	return Number{value: value}, nil
}

// parseExponent returns the exponent that text holds, or 0 if text is empty.
// It reports false if the exponent is outside the package limit.
func parseExponent(text string) (int, bool) {
	if text == "" {
		text = zero
	}

	exponent, err := strconv.Atoi(text)

	return exponent, err == nil &&
		-maxExponent <= exponent && exponent <= maxExponent
}

// movePoint returns number times ten to the power exponent, without leading
// zeros in the integer part or trailing zeros in the fraction.
func movePoint(number string, exponent int) string {
	integer, fraction, _ := strings.Cut(number, decimalPoint)

	// Add zeros on both sides, so that the point stays inside the digits.
	before := strings.Repeat(zero, max(noItems, -exponent))
	after := strings.Repeat(zero, max(noItems, exponent))
	digits := before + integer + fraction + after
	point := len(before) + len(integer) + exponent

	integer = strings.TrimLeft(digits[:point], zero)
	fraction = strings.TrimRight(digits[point:], zero)

	if integer == "" {
		integer = zero
	}

	if fraction == "" {
		return integer
	}

	return integer + decimalPoint + fraction
}

// String returns the exact number as a JSON number without an exponent, for
// example "0.25", "-3" or "1500".
func (n Number) String() string {
	if n.value == "" {
		return zero
	}

	return n.value
}

// isBetween reports whether low <= n <= high.
func (n Number) isBetween(low, high int64) bool {
	value, ok := new(big.Rat).SetString(n.String())

	return ok && value.Cmp(big.NewRat(low, wholeNumber)) >= equalNumbers &&
		value.Cmp(big.NewRat(high, wholeNumber)) <= equalNumbers
}

// hasAtMostDecimals reports whether n has at most limit decimals. Zeros at the
// end do not count.
func (n Number) hasAtMostDecimals(limit int) bool {
	_, decimals, _ := strings.Cut(n.String(), ".")

	return len(decimals) <= limit
}
