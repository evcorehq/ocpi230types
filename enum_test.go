//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestParseRole_AcceptsAValueOfTheSpec(t *testing.T) {
	t.Parallel()

	got, err := ocpi230types.ParseRole("EMSP")
	if err != nil || got != ocpi230types.RoleEMSP || got.String() != "EMSP" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestParseRole_RefusesOtherValues(t *testing.T) {
	t.Parallel()

	tests := map[string]error{
		"":    ocpi230types.ErrEmptyValue,
		"HUB": ocpi230types.ErrInvalidValue,
		"cpo": ocpi230types.ErrInvalidValue,
		"C P": ocpi230types.ErrInvalidValue,
	}
	for input, want := range tests {
		got, err := ocpi230types.ParseRole(input)
		if !errors.Is(err, want) || got != "" {
			t.Errorf("%q: got %q, %v, want %v", input, got, err, want)
		}
	}
}
