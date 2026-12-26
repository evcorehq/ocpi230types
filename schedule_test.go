//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestStatusSchedule(t *testing.T) {
	t.Parallel()

	end := create(t, ocpi230types.NewDateTime, "2026-02-01T00:00:00Z")
	fields := ocpi230types.StatusScheduleFields{
		PeriodBegin: create(
			t, ocpi230types.NewDateTime, "2026-01-01T00:00:00Z",
		),
		PeriodEnd: &end,
		Status:    ocpi230types.StatusPlanned,
	}
	schedule := create(t, ocpi230types.NewStatusSchedule, fields)

	if schedule.PeriodBegin() != fields.PeriodBegin ||
		*schedule.PeriodEnd() != end || schedule.Status() != fields.Status {
		t.Errorf(mismatch, schedule, fields)
	}

	checkString(t, schedule, "StatusSchedule{"+
		"period_begin: 2026-01-01T00:00:00Z, "+
		"period_end: 2026-02-01T00:00:00Z, status: PLANNED}")

	fields.Status = ""
	_, err := ocpi230types.NewStatusSchedule(fields)
	checkErrors(t, err, "status"+empty)
}
