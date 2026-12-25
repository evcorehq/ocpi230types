package ocpi230types

import (
	"errors"
	"fmt"
	"net/url"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*URL)(nil)

const (
	urlType    = "URL"
	urlSection = "Types, URL"
	// urlMax is the maximum length: "An URL a string(255) type".
	urlMax = 255
)

// URL is the OCPI 2.3.0 type URL: "An URL a string(255) type following the
// w3.org spec".
//
// Spec: OCPI 2.3.0 Edition 2, Types, URL.
type URL struct{ value string }

// NewURL creates a [URL]. It returns an error that joins one
// [*ValidationError] for each broken rule. Each one wraps:
//   - [ErrEmptyValue] if value is empty.
//   - [ErrInvalidValue] if value has more than 255 characters or a character
//     that is not printable.
//   - ErrInvalidValue if value is not a URL with a scheme, such as "https". So
//     "#NA", which the string types accept, is not a URL.
//
// The spec does not limit the schemes. Check the scheme and the host before
// you send a request to a URL that you received.
func NewURL(value string) (URL, error) {
	_, err := stringOf(urlMax).check(value)

	parsed, parseErr := url.Parse(value)
	if parseErr != nil || parsed.Scheme == "" {
		// parseErr is left out, because its text holds the refused value.
		err = errors.Join(err, refused(
			urlType, value, "the value must be a URL with a scheme", urlSection,
		))
	}

	if err != nil {
		return URL{}, err
	}

	return URL{value: value}, nil
}

// Value returns the URL as it was received.
func (u URL) Value() string { return u.value }

// String returns the URL as it was received.
func (u URL) String() string { return u.value }
