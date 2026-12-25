//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// errAnother is an error that is not a *ValidationError.
var errAnother = errors.New("another error")

// newError returns a *ValidationError for field that wraps sentinel.
func newError(
	field, value string,
	sentinel error,
) *ocpi230types.ValidationError {
	return &ocpi230types.ValidationError{
		Field:   field,
		Type:    "Role",
		Value:   value,
		Rule:    "the rule",
		Section: "Types, Role",
		Err:     sentinel,
	}
}

func TestValidationError_Error(t *testing.T) {
	t.Parallel()

	tests := map[string]*ocpi230types.ValidationError{
		"roles[0].role: invalid value (3 bytes): the rule " +
			"(Role; OCPI 2.3.0, Types, Role)": newError(
			"roles[0].role", "HUB", ocpi230types.ErrInvalidValue,
		),
		"value cannot be empty: the rule " +
			"(Role; OCPI 2.3.0, Types, Role)": newError(
			"", "", ocpi230types.ErrEmptyValue,
		),
	}
	for want, err := range tests {
		if got := err.Error(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

func TestValidationError_HidesTheValue(t *testing.T) {
	t.Parallel()

	const secret = "012345678905880"

	err := newError("uid", secret, ocpi230types.ErrInvalidValue)
	if strings.Contains(err.Error(), secret) {
		t.Errorf("the text holds the refused value: %s", err)
	}
}

func TestValidationErrors_FindsEveryError(t *testing.T) {
	t.Parallel()

	first := newError("a", "x", ocpi230types.ErrInvalidValue)
	second := newError("b", "", ocpi230types.ErrEmptyValue)
	third := newError("c", "y", ocpi230types.ErrInvalidValue)
	err := errors.Join(
		first,
		fmt.Errorf("wrapped: %w", errors.Join(second, third)),
		errAnother,
	)

	got := ocpi230types.ValidationErrors(err)
	want := []*ocpi230types.ValidationError{first, second, third}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestValidationErrors_FindsNone(t *testing.T) {
	t.Parallel()

	var typedNil *ocpi230types.ValidationError

	for _, err := range []error{nil, typedNil, errAnother} {
		if got := ocpi230types.ValidationErrors(err); got != nil {
			t.Errorf("got %v, want nil", got)
		}
	}
}
