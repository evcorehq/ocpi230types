//go:build !unit && !integration

package ocpi230types_test

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

// isListed calls the method of an enum type that reports whether the spec
// lists value: IsKnown of an OpenEnum, IsValid of an enum. It stops the test
// if the type does not have that method.
func (e specEnum) isListed(t *testing.T, enum reflect.Type, value string) bool {
	t.Helper()

	name := "IsValid"
	if e.open {
		name = "IsKnown"
	}

	method := reflect.ValueOf(value).Convert(enum).MethodByName(name)
	if !method.IsValid() {
		t.Fatalf("%v has no method %s", enum, name)
	}

	return method.Call(nil)[resultValue].Bool()
}

// Every enum of the package lists each value of its spec table, and no value of
// another table.
func TestEnums_MatchTheSpec(t *testing.T) {
	t.Parallel()

	tables := readSpecTables(t)
	enums := allConstructors().enums()

	for _, spec := range tables.enums {
		enum, exists := enums[spec.name]
		if !exists {
			continue
		}

		got := slices.DeleteFunc(tables.enumValues(), func(v string) bool {
			return !spec.isListed(t, enum, v)
		})
		want := slices.Sorted(slices.Values(spec.values))

		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", spec.name, got, want)
		}
	}
}

// Every Parse function accepts the values of its spec table. For another value
// it returns an error, unless the type is an OpenEnum.
func TestEnums_ParseTheValuesOfTheSpec(t *testing.T) {
	t.Parallel()

	const other = "ANOTHER_VALUE"

	all := allConstructors()
	enums := all.enums()

	for _, spec := range readSpecTables(t).enums {
		enum, exists := enums[spec.name]
		if !exists {
			continue
		}

		checkValues(t, all, enum, spec.values)

		_, err := all.read(enum, other)
		if accepted := err == nil; accepted != spec.open {
			t.Errorf("%s: got %v for another value", spec.name, err)
		}
	}
}

// checkValues checks that the Parse function of enum accepts and keeps values.
func checkValues(
	t *testing.T, all constructors, enum reflect.Type, values []string,
) {
	t.Helper()

	for _, value := range values {
		got, err := all.read(enum, value)
		if err != nil || fmt.Sprint(got.Interface()) != value {
			t.Errorf("%v: %s became %v, %v", enum, value, got, err)
		}
	}
}
