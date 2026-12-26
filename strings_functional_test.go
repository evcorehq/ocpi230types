//go:build !unit && !integration

package ocpi230types_test

import (
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// lengthInName matches the length in the name of a string type, for example
// "CiString36".
var lengthInName = regexp.MustCompile(`^(?:Ci)?String(\d+)$`)

// lengthText is the group of lengthInName that holds the length.
const lengthText = 1

// Every string type has the maximum length that its name gives.
func TestStrings_HaveTheLengthOfTheirName(t *testing.T) {
	t.Parallel()

	all := allConstructors()

	for typ := range all {
		match := lengthInName.FindStringSubmatch(typ.Name())
		if match == nil {
			continue
		}

		length, err := strconv.Atoi(match[lengthText])
		if err != nil {
			t.Fatal(err)
		}

		checkLength(t, all, typ, length)
	}
}

// checkLength checks that typ accepts and keeps a text of length characters,
// and refuses a longer one.
func checkLength(t *testing.T, all constructors, typ reflect.Type, length int) {
	t.Helper()

	const letter = "a"

	longest := strings.Repeat(letter, length)

	value, err := all.read(typ, longest)
	if err != nil {
		t.Errorf("%v: %v", typ, err)

		return
	}

	for _, method := range []string{"Value", "String"} {
		got := value.MethodByName(method).Call(nil)[resultValue].String()
		if got != longest {
			t.Errorf("%v.%s: got %q, want %q", typ, method, got, longest)
		}
	}

	_, err = all.read(typ, longest+letter)
	if err == nil {
		t.Errorf("%v accepts %d characters", typ, length+len(letter))
	}
}

// Every type that has an Equal method ignores case in it.
func TestCiStrings_IgnoreCase(t *testing.T) {
	t.Parallel()

	all := allConstructors()

	for typ := range all {
		if _, exists := typ.MethodByName("Equal"); !exists {
			continue
		}

		checkIgnoresCase(t, all, typ)
	}
}

// checkIgnoresCase checks that Equal of typ ignores case.
func checkIgnoresCase(t *testing.T, all constructors, typ reflect.Type) {
	t.Helper()

	lower, lowerErr := all.read(typ, "nl")
	upper, upperErr := all.read(typ, "NL")

	if lowerErr != nil || upperErr != nil {
		t.Fatal(lowerErr, upperErr)
	}

	equal := lower.MethodByName("Equal").Call([]reflect.Value{upper})
	if !equal[resultValue].Bool() {
		t.Errorf("%v.Equal does not ignore case", typ)
	}
}
