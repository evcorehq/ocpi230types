package ocpi230types

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*DateTime)(nil)

const (
	dateTimeType    = "DateTime"
	dateTimeSection = "Types, DateTime"
	// dateTimeMax is the maximum length: "formatted as string(25)".
	dateTimeMax = 25
	// dateTimeLayout reads and writes a timestamp without its designator.
	// time.Parse also accepts a fraction after the seconds.
	dateTimeLayout = "2006-01-02T15:04:05.999999999"
	// utcDesignator is the optional last character of a timestamp.
	utcDesignator = "Z"
)

// dateTimeShape matches the six forms that the spec lists.
var dateTimeShape = regexp.MustCompile(
	`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z?$`,
)

// DateTime is the OCPI 2.3.0 type DateTime: a point in time in UTC.
//
// The spec says: "All timestamps are formatted as string(25) following RFC
// 3339, with some additional limitations. All timestamps SHALL be in UTC. The
// absence of the timezone designator implies a UTC timestamp. Fractional
// seconds MAY be used."
//
// Two DateTime values are equal with == when they hold the same point in time.
// The zero value is 0001-01-01T00:00:00Z.
//
// Spec: OCPI 2.3.0 Edition 2, Types, DateTime.
type DateTime struct{ value time.Time }

// NewDateTime creates a [DateTime] from its text. It accepts only the forms
// that the spec lists ("other formats/patterns are not allowed"):
//
//	2015-06-29T20:39:09Z      2015-06-29T20:39:09
//	2016-12-29T17:45:09.2Z    2016-12-29T17:45:09.2
//	2018-01-01T01:08:01.123Z  2018-01-01T01:08:01.123
//
// The fraction can have any number of digits, as long as the text has at most
// 25 characters. An offset is refused, also "+00:00": "+00:00 is not the same
// as UTC".
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if value is empty.
//   - [ErrInvalidValue] if value has another form or more than 25 characters.
//   - ErrInvalidValue if a part is out of range, such as February 30. Second
//     60, a leap second, is also refused, because [time.Time] cannot hold it.
//
// To create a DateTime from a [time.Time], format it in UTC first:
//
//	NewDateTime(t.UTC().Format("2006-01-02T15:04:05.999Z"))
func NewDateTime(value string) (DateTime, error) {
	if len(value) > dateTimeMax || !dateTimeShape.MatchString(value) {
		return DateTime{}, refused(
			dateTimeType, value,
			"the form must be YYYY-MM-DDThh:mm:ss[.fraction][Z], in UTC, "+
				"with at most 25 characters",
			dateTimeSection,
		)
	}

	parsed, err := time.Parse(
		dateTimeLayout, strings.TrimSuffix(value, utcDesignator),
	)
	if err != nil {
		return DateTime{}, refused(
			dateTimeType, value,
			"the date and the time must exist, and a leap second is not "+
				"supported",
			dateTimeSection,
		)
	}

	return DateTime{value: parsed}, nil
}

// Time returns the point in time, in UTC.
func (d DateTime) Time() time.Time { return d.value }

// String returns the timestamp in a form that the spec lists, with the
// designator Z and without trailing zeros in the fraction.
//
// One case has no Z: a fraction of five digits, which [NewDateTime] accepts
// only without it. With a Z the text would have 26 characters.
func (d DateTime) String() string {
	text := d.value.Format(dateTimeLayout)
	if len(text) == dateTimeMax {
		return text
	}

	return text + utcDesignator
}
