//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpi230types"
)

// Timestamps that the tests share, as String writes them.
const (
	seconds    = "2015-06-29T20:39:09Z"
	tenths     = "2016-12-29T17:45:09.2Z"
	millis     = "2018-01-01T01:08:01.123Z"
	fiveDigits = "2018-01-01T01:08:01.12345"
)

func TestNewDateTime_AcceptsTheFormsOfTheSpec(t *testing.T) {
	t.Parallel()

	// The key is the input and the value is the text that String returns.
	for input, want := range map[string]string{
		seconds:                     seconds,
		"2015-06-29T20:39:09":       seconds,
		tenths:                      tenths,
		"2016-12-29T17:45:09.2":     tenths,
		millis:                      millis,
		"2018-01-01T01:08:01.123":   millis,
		"2018-01-01T01:08:01.1200Z": "2018-01-01T01:08:01.12Z",
		fiveDigits:                  fiveDigits,
		"2024-02-29T00:00:00Z":      "2024-02-29T00:00:00Z",
	} {
		got, err := ocpi230types.NewDateTime(input)
		if err != nil || got.String() != want {
			t.Errorf("%q: got %v, %v, want %v", input, got, err, want)
		}
	}
}

func TestNewDateTime_RefusesOtherText(t *testing.T) {
	t.Parallel()

	for input, want := range map[string]error{
		"":                           ocpi230types.ErrEmptyValue,
		"#NA":                        ocpi230types.ErrInvalidValue,
		"2015-06-29":                 ocpi230types.ErrInvalidValue,
		"2015-06-29T20:39Z":          ocpi230types.ErrInvalidValue,
		"2015-06-29 20:39:09Z":       ocpi230types.ErrInvalidValue,
		"2015-06-29t20:39:09z":       ocpi230types.ErrInvalidValue,
		"2015-06-29T20:39:09.Z":      ocpi230types.ErrInvalidValue,
		"2015-06-29T20:39:09,2Z":     ocpi230types.ErrInvalidValue,
		"2015-06-29T20:39:09+00:00":  ocpi230types.ErrInvalidValue,
		"2015-06-29T20:39:09Z\n":     ocpi230types.ErrInvalidValue,
		"2018-01-01T01:08:01.12345Z": ocpi230types.ErrInvalidValue,
		"2015-02-30T00:00:00Z":       ocpi230types.ErrInvalidValue,
		"2015-06-29T24:00:00Z":       ocpi230types.ErrInvalidValue,
		"2016-12-31T23:59:60Z":       ocpi230types.ErrInvalidValue,
	} {
		got, err := ocpi230types.NewDateTime(input)
		if !errors.Is(err, want) || got != (ocpi230types.DateTime{}) {
			t.Errorf("%q: got %v, %v, want %v", input, got, err, want)
		}
	}
}

func TestDateTime_Time(t *testing.T) {
	t.Parallel()

	want, err := time.Parse(time.RFC3339, seconds)
	if err != nil {
		t.Fatal(err)
	}

	with, withErr := ocpi230types.NewDateTime(seconds)
	without, withoutErr := ocpi230types.NewDateTime(
		strings.TrimSuffix(seconds, "Z"),
	)

	if withErr != nil || withoutErr != nil {
		t.Fatal(withErr, withoutErr)
	}

	if with.Time() != want || with != without {
		t.Errorf("got %v and %v, want %v", with.Time(), without.Time(), want)
	}
}

func FuzzNewDateTime(f *testing.F) {
	for _, seed := range []string{
		seconds, fiveDigits, "", "0000",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		first, err := ocpi230types.NewDateTime(input)
		if err != nil {
			return
		}

		second, err := ocpi230types.NewDateTime(first.String())
		if err != nil || second != first {
			t.Errorf("%q: %v became %v, %v", input, first, second, err)
		}
	})
}
