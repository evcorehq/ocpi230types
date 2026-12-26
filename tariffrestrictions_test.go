//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestNewTariffRestrictions_ChecksTheFields(t *testing.T) {
	t.Parallel()

	var fields ocpi230types.TariffRestrictionsFields

	start := create(t, ocpi230types.NewString5, "24:00")
	end := create(t, ocpi230types.NewString5, "")
	date := create(t, ocpi230types.NewString10, "2015-13-01")
	absent := create(t, ocpi230types.NewString10, noData)

	fields.StartTime, fields.EndTime = &start, &end
	fields.StartDate, fields.EndDate = &date, &absent
	fields.DayOfWeek = []ocpi230types.DayOfWeek{"Monday"}
	fields.Reservation = new(ocpi230types.ReservationRestrictionType("NO"))

	_, err := ocpi230types.NewTariffRestrictions(fields)
	checkErrors(t, err, "start_time", "end_time"+empty, "start_date",
		"day_of_week[0]", "reservation")
}
