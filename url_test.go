//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

const validURL = "https://www.example.com/ocpi/2.3.0?a=b#c"

func TestNewURL_AcceptsURLsWithScheme(t *testing.T) {
	t.Parallel()

	const maxLength = 255

	longest := validURL + strings.Repeat(letter, maxLength-len(validURL))
	for _, value := range []string{validURL, longest, "mailto:a@example.com"} {
		got, err := ocpi230types.NewURL(value)
		if err != nil || got.Value() != value || got.String() != value {
			t.Errorf("%q: got %q, %v", value, got, err)
		}
	}

	checkRefused(t, longest+letter, ocpi230types.NewURL)
}

func TestNewURL_RefusesOtherText(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"www.example.com", "/ocpi/2.3.0", "://a", "https://a\n", noData,
	} {
		checkRefused(t, value, ocpi230types.NewURL)
	}

	_, err := ocpi230types.NewURL("")
	if !errors.Is(err, ocpi230types.ErrEmptyValue) {
		t.Errorf("got %v, want ErrEmptyValue", err)
	}
}

func TestNewURL_ErrorHidesTheValue(t *testing.T) {
	t.Parallel()

	const secret = "secret"

	_, err := ocpi230types.NewURL("https://user:" + secret + "@a b\x7f")
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Errorf("got %v, want an error without the value", err)
	}
}

func FuzzNewURL(f *testing.F) {
	for _, seed := range []string{validURL, "", noData, "a:", "://"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value string) {
		got, err := ocpi230types.NewURL(value)
		if err == nil && got.Value() != value {
			t.Errorf("%q became %q", value, got)
		}

		if err != nil && got != (ocpi230types.URL{}) {
			t.Errorf("%q: got %q with an error", value, got)
		}
	})
}
