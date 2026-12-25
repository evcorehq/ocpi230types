//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestNewNumber_KeepsTheExactValue(t *testing.T) {
	t.Parallel()

	const (
		zero     = "0"
		tenth    = "0.1"
		exponent = 400
	)

	// The key is the input and the value is the text that String returns.
	for input, want := range map[string]string{
		zero:       zero,
		"-0.00":    zero,
		"0e5":      zero,
		tenth:      tenth,
		"0.10":     tenth,
		"-3":       "-3",
		"100":      "100",
		"12.34567": "12.34567",
		"1e3":      "1000",
		"1.5E+3":   "1500",
		"1.2345e2": "123.45",
		"25e-1":    "2.5",
		"-25e-4":   "-0.0025",
		"0.001e3":  "1",
		"1e400":    "1" + strings.Repeat(zero, exponent),
		"123456789012345678901234567890.123456789": "" +
			"123456789012345678901234567890.123456789",
	} {
		got, err := ocpi230types.NewNumber(input)
		if err != nil || got.String() != want {
			t.Errorf("%q: got %v, %v, want %v", input, got, err, want)
		}
	}
}

func TestNewNumber_RefusesOtherText(t *testing.T) {
	t.Parallel()

	for input, want := range map[string]error{
		"":              ocpi230types.ErrEmptyValue,
		noData:          ocpi230types.ErrInvalidValue,
		"+1":            ocpi230types.ErrInvalidValue,
		"01":            ocpi230types.ErrInvalidValue,
		".5":            ocpi230types.ErrInvalidValue,
		"5.":            ocpi230types.ErrInvalidValue,
		"1,5":           ocpi230types.ErrInvalidValue,
		"1\t":           ocpi230types.ErrInvalidValue,
		"1\n":           ocpi230types.ErrInvalidValue,
		"1e":            ocpi230types.ErrInvalidValue,
		"0x1":           ocpi230types.ErrInvalidValue,
		"NaN":           ocpi230types.ErrInvalidValue,
		"-Infinity":     ocpi230types.ErrInvalidValue,
		"1e401":         ocpi230types.ErrInvalidValue,
		"1e-401":        ocpi230types.ErrInvalidValue,
		"1e999999999":   ocpi230types.ErrInvalidValue,
		"1e99999999999": ocpi230types.ErrInvalidValue,
	} {
		got, err := ocpi230types.NewNumber(input)
		if !errors.Is(err, want) || got != (ocpi230types.Number{}) {
			t.Errorf("%q: got %v, %v, want %v", input, got, err, want)
		}
	}
}

func TestNumber_EqualValuesAreEqual(t *testing.T) {
	t.Parallel()

	first, firstErr := ocpi230types.NewNumber("1.50")
	second, secondErr := ocpi230types.NewNumber("15e-1")

	if firstErr != nil || secondErr != nil || first != second {
		t.Errorf("got %v, %v and %v, %v", first, firstErr, second, secondErr)
	}
}

// FuzzNewNumber compares each accepted number with the value that math/big
// reads from the same text.
func FuzzNewNumber(f *testing.F) {
	for _, seed := range []string{
		"0", "-0.10", "1.5e3", "25e-4", "1e999999999", "", "01",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		got, err := ocpi230types.NewNumber(input)
		if err == nil {
			checkSameNumber(t, input, got)
		}
	})
}

// checkSameNumber checks that number holds the value of input, and that its
// text gives the same Number again.
func checkSameNumber(t *testing.T, input string, number ocpi230types.Number) {
	t.Helper()

	if readExactly(t, number.String()) != readExactly(t, input) {
		t.Errorf("%q became %v", input, number)
	}

	again, err := ocpi230types.NewNumber(number.String())
	if err != nil || again != number {
		t.Errorf("%v became %v, %v", number, again, err)
	}
}

// readExactly returns the number in text as a fraction in its lowest terms.
func readExactly(t *testing.T, text string) string {
	t.Helper()

	number, ok := new(big.Rat).SetString(text)
	if !ok {
		t.Fatalf("math/big cannot read %q", text)
	}

	return number.String()
}
