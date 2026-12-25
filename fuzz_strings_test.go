//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// fuzzText checks that a text type never panics, refuses with ErrInvalidValue
// and the zero value, and keeps what it accepts. The lengths share one code
// path, so one length of each kind is enough.
func fuzzText[T text](f *testing.F, create func(string) (T, error)) {
	f.Helper()

	for _, seed := range []string{"", "NL", accented, noData, "\n", "\xff"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value string) {
		var zero T

		got, err := create(value)

		switch {
		case err == nil && got.Value() != value:
			t.Errorf("%q became %q", value, got.Value())
		case err != nil && (got != zero ||
			!errors.Is(err, ocpi230types.ErrInvalidValue)):
			t.Errorf("%q: got %q, %v", value, got.Value(), err)
		default: // Accepted and kept, or refused in the right way.
		}
	})
}

func FuzzString2(f *testing.F) { fuzzText(f, ocpi230types.NewString2) }

func FuzzCiString2(f *testing.F) { fuzzText(f, ocpi230types.NewCiString2) }
