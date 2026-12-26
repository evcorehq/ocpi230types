//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// cdrLocationFields returns the required fields of a CdrLocation for a
// reservation that never became a session.
func cdrLocationFields(t *testing.T) ocpi230types.CdrLocationFields {
	t.Helper()

	var fields ocpi230types.CdrLocationFields

	location := locationFields(t)

	fields.Id = location.Id
	fields.Address = create(t, ocpi230types.NewString45, "Laan 3A")
	fields.City = location.City
	fields.Country = location.Country
	fields.Coordinates = location.Coordinates
	fields.EvseUid = create(t, ocpi230types.NewCiString36, noData)
	fields.EvseId = create(t, ocpi230types.NewCiString48, noData)
	fields.ConnectorId = fields.EvseUid
	fields.ConnectorStandard = ocpi230types.ConnectorTypeIEC62196T2
	fields.ConnectorFormat = ocpi230types.ConnectorFormatSocket
	fields.ConnectorPowerType = ocpi230types.PowerTypeAC3Phase

	return fields
}

func TestCdrLocation(t *testing.T) {
	t.Parallel()

	fields := cdrLocationFields(t)

	checkString(t, create(t, ocpi230types.NewCdrLocation, fields),
		"CdrLocation{id: LOC1, address: Laan 3A, city: Gent, country: BEL, "+
			"coordinates: "+fields.Coordinates.String()+", evse_uid: #NA, "+
			"evse_id: #NA, connector_id: #NA, "+
			"connector_standard: IEC_62196_T2, connector_format: SOCKET, "+
			"connector_power_type: AC_3_PHASE}")

	fields.ConnectorStandard = "\n"
	fields.ConnectorFormat, fields.ConnectorPowerType = "", "AC"

	_, err := ocpi230types.NewCdrLocation(fields)
	checkErrors(t, err, "connector_standard", "connector_format"+empty,
		"connector_power_type")
}
