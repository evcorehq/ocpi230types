//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// Text that the tests share. accented has two characters in four bytes.
const (
	accented = "ñü"
	letter   = "a"
	noData   = "#NA"
)

// text is the method set that the string and CiString types share.
type text interface {
	comparable
	Value() string
	String() string
}

// checkText checks the rules of one text type. limit is its maximum length.
func checkText[T text](
	t *testing.T, limit int, create func(string) (T, error),
) {
	t.Helper()

	longest := strings.Repeat(letter, limit)
	for _, value := range []string{"", longest, noData} {
		got, err := create(value)
		if err != nil || got.Value() != value || got.String() != value {
			t.Errorf("%q: got %q, %v", value, got.Value(), err)
		}
	}

	checkRefused(t, longest+letter, create)
	checkRefused(t, "\n", create)
}

// checkRefused checks that create refuses value and returns the zero value.
func checkRefused[T text](
	t *testing.T, value string, create func(string) (T, error),
) {
	t.Helper()

	var zero T

	got, err := create(value)
	if !errors.Is(err, ocpi230types.ErrInvalidValue) || got != zero {
		t.Errorf("%q: got %q, %v", value, got.Value(), err)
	}
}

func TestStrings(t *testing.T) {
	t.Parallel()

	const max2, max64, max100, max512 = 2, 64, 100, 512

	checkText(t, max2, ocpi230types.NewString2)
	checkText(t, max64, ocpi230types.NewString64)
	checkText(t, max100, ocpi230types.NewString100)
	checkText(t, max512, ocpi230types.NewString512)
}

func TestString2_CountsCharacters(t *testing.T) {
	t.Parallel()

	got, err := ocpi230types.NewString2(accented)
	if err != nil || got.Value() != accented {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestString_HasNoLimit(t *testing.T) {
	t.Parallel()

	const length = 100_000

	value := strings.Repeat(letter, length)

	got, err := ocpi230types.NewString(value)
	if err != nil || got.Value() != value || got.String() != value {
		t.Errorf("got %d bytes, %v", len(got.Value()), err)
	}
}

func TestString_RefusesOtherCharacters(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"a\tb", "a\r", "\x00", "\x7f", "\xff"} {
		checkRefused(t, value, ocpi230types.NewString)
	}
}

func TestString2_ReportsEveryBrokenRule(t *testing.T) {
	t.Parallel()

	const want = 2

	_, err := ocpi230types.NewString2("too\nlong")
	if got := ocpi230types.ValidationErrors(err); len(got) != want {
		t.Errorf("got %v, want %d errors", got, want)
	}
}
