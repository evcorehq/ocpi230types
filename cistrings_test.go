//go:build !functional && !integration

package ocpi230types_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// checkEqual checks that Equal ignores case and nothing else.
func checkEqual[T interface{ Equal(other T) bool }](
	t *testing.T, create func(string) (T, error),
) {
	t.Helper()

	lower, lowerErr := create("nl")
	upper, upperErr := create("NL")
	other, otherErr := create("BE")

	if lowerErr != nil || upperErr != nil || otherErr != nil {
		t.Fatal(lowerErr, upperErr, otherErr)
	}

	if !lower.Equal(upper) || lower.Equal(other) {
		t.Errorf("%T: Equal must ignore case, and only case", lower)
	}
}

func TestCiStrings_Equal(t *testing.T) {
	t.Parallel()

	checkEqual(t, ocpi230types.NewCiString)
	checkEqual(t, ocpi230types.NewCiString2)
	checkEqual(t, ocpi230types.NewCiString3)
	checkEqual(t, ocpi230types.NewCiString4)
	checkEqual(t, ocpi230types.NewCiString5)
}

func TestCiStrings(t *testing.T) {
	t.Parallel()

	const max2, max3, max4, max5 = 2, 3, 4, 5

	checkText(t, max2, ocpi230types.NewCiString2)
	checkText(t, max3, ocpi230types.NewCiString3)
	checkText(t, max4, ocpi230types.NewCiString4)
	checkText(t, max5, ocpi230types.NewCiString5)
}

func TestCiString_HasNoLimit(t *testing.T) {
	t.Parallel()

	const length = 100_000

	_, err := ocpi230types.NewCiString(strings.Repeat(letter, length))
	if err != nil {
		t.Error(err)
	}
}

func TestCiString_AcceptsOnlyPrintableASCII(t *testing.T) {
	t.Parallel()

	const printable = " !09AZaz~"

	got, err := ocpi230types.NewCiString(printable)
	if err != nil || got.Value() != printable || got.String() != printable {
		t.Errorf("got %q, %v", got, err)
	}

	for _, value := range []string{accented, "a\tb", "\x7f", "\xff"} {
		checkRefused(t, value, ocpi230types.NewCiString)
	}
}
