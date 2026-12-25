//go:build !unit && !integration

package ocpi230types_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// enumChecks returns, for each enum of the package, the function that reports
// whether the spec lists a value: IsValid of an enum, IsKnown of an OpenEnum.
func enumChecks() map[string]func(value string) bool {
	return map[string]func(value string) bool{
		"ImageCategory": func(v string) bool {
			return ocpi230types.ImageCategory(v).IsKnown()
		},
		"Role": func(v string) bool { return ocpi230types.Role(v).IsValid() },
	}
}

// Every enum of the package accepts each value of its spec table, and no value
// of another table.
func TestEnums_MatchTheSpec(t *testing.T) {
	t.Parallel()

	tables := readSpecTables(t)
	checks := enumChecks()

	for _, enum := range tables.enums {
		check, exists := checks[enum.name]
		if !exists {
			continue
		}

		got := slices.DeleteFunc(tables.enumValues(), func(v string) bool {
			return !check(v)
		})
		want := slices.Sorted(slices.Values(enum.values))

		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", enum.name, got, want)
		}
	}
}
