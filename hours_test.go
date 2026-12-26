//go:build !functional && !integration

package ocpi230types_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// The first and the last day of the week, and the numbers next to them.
const (
	beforeMonday = 0
	monday       = 1
	sunday       = 7
	afterSunday  = 8
)

// regularHours returns the fields of a period on weekday.
func regularHours(
	t *testing.T, weekday int, begin, end string,
) ocpi230types.RegularHoursFields {
	t.Helper()

	return ocpi230types.RegularHoursFields{
		Weekday:     weekday,
		PeriodBegin: create(t, ocpi230types.NewString5, begin),
		PeriodEnd:   create(t, ocpi230types.NewString5, end),
	}
}

func TestRegularHours(t *testing.T) {
	t.Parallel()

	fields := regularHours(t, sunday, "00:00", "23:59")
	hours := create(t, ocpi230types.NewRegularHours, fields)

	if hours.Weekday() != sunday ||
		hours.PeriodBegin() != fields.PeriodBegin ||
		hours.PeriodEnd() != fields.PeriodEnd {
		t.Errorf(mismatch, hours, fields)
	}

	checkString(t, hours,
		"RegularHours{weekday: 7, period_begin: 00:00, period_end: 23:59}")
}

func TestNewRegularHours_ChecksTheRules(t *testing.T) {
	t.Parallel()

	const (
		begin, end = "period_begin", "period_end"
		early      = "08:00"
		late       = "20:00"
	)

	for _, test := range []struct {
		weekday    int
		begin, end string
		want       []string
	}{
		{monday, early, late, []string{}},
		{monday, noData, late, []string{}},
		{monday, early, noData, []string{}},
		{beforeMonday, early, late, []string{"weekday"}},
		{afterSunday, "", "", []string{"weekday", begin + empty, end + empty}},
		{monday, "24:00", "8:00", []string{begin, end}},
		{monday, "08.00", late, []string{begin}},
		{monday, early, "20:60", []string{end}},
		{monday, early, early, []string{end}},
		{monday, late, early, []string{end}},
	} {
		_, err := ocpi230types.NewRegularHours(
			regularHours(t, test.weekday, test.begin, test.end),
		)
		checkErrors(t, err, test.want...)
	}
}

func TestHours(t *testing.T) {
	t.Parallel()

	exception := ocpi230types.ExceptionalPeriodFields{
		PeriodBegin: create(
			t, ocpi230types.NewDateTime, "2018-12-25T03:00:00Z",
		),
		PeriodEnd: create(
			t, ocpi230types.NewDateTime, "2018-12-25T05:00:00Z",
		),
	}
	period := create(t, ocpi230types.NewExceptionalPeriod, exception)

	if period.PeriodBegin() != exception.PeriodBegin ||
		period.PeriodEnd() != exception.PeriodEnd {
		t.Errorf(mismatch, period, exception)
	}

	checkString(t, period, "ExceptionalPeriod{"+
		"period_begin: 2018-12-25T03:00:00Z, "+
		"period_end: 2018-12-25T05:00:00Z}")

	regular := create(t, ocpi230types.NewRegularHours,
		regularHours(t, monday, "01:00", "06:00"))
	hours := create(t, ocpi230types.NewHours, ocpi230types.HoursFields{
		Twentyfourseven:     false,
		RegularHours:        []ocpi230types.RegularHours{regular, regular},
		ExceptionalOpenings: []ocpi230types.ExceptionalPeriod{period},
		ExceptionalClosings: nil,
	})

	if hours.Twentyfourseven() ||
		!slices.Contains(hours.RegularHours(), regular) ||
		!slices.Contains(hours.ExceptionalOpenings(), period) ||
		hours.ExceptionalClosings() != nil {
		t.Errorf("got %v", hours)
	}

	checkString(t, hours, "Hours{twentyfourseven: false, "+
		"regular_hours: [2 items], exceptional_openings: [1 items]}")
}

func TestNewHours_NeedsRegularHoursUnlessAlwaysOpen(t *testing.T) {
	t.Parallel()

	var fields ocpi230types.HoursFields

	_, err := ocpi230types.NewHours(fields)
	checkErrors(t, err, "regular_hours"+empty)

	fields.Twentyfourseven = true
	create(t, ocpi230types.NewHours, fields)

	fields.RegularHours = []ocpi230types.RegularHours{
		create(t, ocpi230types.NewRegularHours,
			regularHours(t, monday, "01:00", "06:00")),
	}
	_, err = ocpi230types.NewHours(fields)
	checkErrors(t, err, "twentyfourseven")
}
