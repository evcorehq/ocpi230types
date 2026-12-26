//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// connectorFields returns the required fields of a Connector with this
// identifier.
func connectorFields(
	t *testing.T, identifier string,
) ocpi230types.ConnectorFields {
	t.Helper()

	const volt, ampere = 230, 16

	return ocpi230types.ConnectorFields{
		Id:                 create(t, ocpi230types.NewCiString36, identifier),
		Standard:           ocpi230types.ConnectorTypeIEC62196T2,
		Format:             ocpi230types.ConnectorFormatSocket,
		PowerType:          ocpi230types.PowerTypeAC3Phase,
		MaxVoltage:         volt,
		MaxAmperage:        ampere,
		MaxElectricPower:   nil,
		TariffIds:          nil,
		TermsAndConditions: nil,
		Capabilities:       nil,
		LastUpdated:        create(t, ocpi230types.NewDateTime, updated),
	}
}

// updated is the last_updated of the objects in the tests.
const updated = "2019-06-24T12:39:09Z"

func TestConnector(t *testing.T) {
	t.Parallel()

	const watt = 11000

	tariff := create(t, ocpi230types.NewCiString36, "T1")
	terms := create(t, ocpi230types.NewURL, "https://example.com/terms")
	fields := connectorFields(t, "1")
	fields.MaxElectricPower = new(watt)
	fields.TariffIds = []ocpi230types.CiString36{tariff}
	fields.TermsAndConditions = &terms
	fields.Capabilities = []ocpi230types.ConnectorCapability{
		ocpi230types.ConnectorCapabilityISO151182PlugAndCharge,
	}
	connector := create(t, ocpi230types.NewConnector, fields)

	clear(fields.TariffIds)
	clear(fields.Capabilities)

	if connector.TariffIds()[first] != tariff ||
		connector.Capabilities()[first] !=
			ocpi230types.ConnectorCapabilityISO151182PlugAndCharge {
		t.Errorf("got %v, %v", connector.TariffIds(), connector.Capabilities())
	}

	checkString(t, connector, "Connector{id: 1, standard: IEC_62196_T2, "+
		"format: SOCKET, power_type: AC_3_PHASE, max_voltage: 230, "+
		"max_amperage: 16, max_electric_power: 11000, tariff_ids: [1 items], "+
		"terms_and_conditions: https://example.com/terms, "+
		"capabilities: [1 items], last_updated: "+updated+"}")
}

func TestNewConnector_ChecksTheEnums(t *testing.T) {
	t.Parallel()

	fields := connectorFields(t, "1")
	fields.Standard, fields.Format, fields.PowerType = "\n", "PLUG", ""
	fields.Capabilities = []ocpi230types.ConnectorCapability{"NEW", "\n"}

	_, err := ocpi230types.NewConnector(fields)
	checkErrors(t, err,
		"standard", "format", "power_type"+empty, "capabilities[1]")
}
