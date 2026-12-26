//go:build !functional && !integration

package ocpi230types_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestNewCDR_RefusesDimensionsOfSessions(t *testing.T) {
	t.Parallel()

	fields := cdrFields(t)
	fields.ChargingPeriods = append(fields.ChargingPeriods, chargingPeriod(t,
		ocpi230types.CdrDimensionTypeTime,
		ocpi230types.CdrDimensionTypePower,
		ocpi230types.CdrDimensionTypeStateOfCharge,
	))

	_, err := ocpi230types.NewCDR(fields)
	checkErrors(t, err, "charging_periods[1].dimensions[1].type",
		"charging_periods[1].dimensions[2].type")
}

func TestNewCDR_ChecksTheCredit(t *testing.T) {
	t.Parallel()

	const longest = 39

	fields := cdrFields(t)
	fields.Id = create(
		t, ocpi230types.NewCiString39, strings.Repeat(letter, longest),
	)
	fields.Credit = new(false)

	_, err := ocpi230types.NewCDR(fields)
	checkErrors(t, err, "id")

	fields.Credit = new(true)

	_, err = ocpi230types.NewCDR(fields)
	checkErrors(t, err, "credit_reference_id"+empty)

	fields.CreditReferenceId = &fields.Id
	create(t, ocpi230types.NewCDR, fields)
}
