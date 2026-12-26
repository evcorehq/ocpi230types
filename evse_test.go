//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// evseFields returns the required fields of an EVSE with this identifier and
// one Connector.
func evseFields(t *testing.T, identifier string) ocpi230types.EVSEFields {
	t.Helper()

	return ocpi230types.EVSEFields{
		Uid:            create(t, ocpi230types.NewCiString36, identifier),
		EvseId:         nil,
		Status:         ocpi230types.StatusAvailable,
		StatusSchedule: nil,
		Capabilities:   nil,
		Connectors: []ocpi230types.Connector{
			create(t, ocpi230types.NewConnector, connectorFields(t, "1")),
		},
		FloorLevel:               nil,
		Coordinates:              nil,
		PhysicalReference:        nil,
		Directions:               nil,
		ParkingRestrictions:      nil,
		Parking:                  nil,
		Images:                   nil,
		AcceptedServiceProviders: nil,
		LastUpdated:              create(t, ocpi230types.NewDateTime, updated),
	}
}

// evseUid is the uid of the EVSE in the tests.
const evseUid = "3256"

func TestEVSE(t *testing.T) {
	t.Parallel()

	evseId := create(t, ocpi230types.NewCiString48, "BE*BEC*E041503001")
	floor := create(t, ocpi230types.NewString4, "-1")
	reference := create(t, ocpi230types.NewString16, "3")
	fields := evseFields(t, evseUid)
	fields.EvseId = &evseId
	fields.Capabilities = []ocpi230types.Capability{
		ocpi230types.CapabilityReservable,
	}
	fields.FloorLevel = &floor
	fields.PhysicalReference = &reference
	evse := create(t, ocpi230types.NewEVSE, fields)

	clear(fields.Capabilities)

	if evse.Capabilities()[first] != ocpi230types.CapabilityReservable {
		t.Errorf("got %v", evse.Capabilities())
	}

	checkString(t, evse, "EVSE{uid: 3256, evse_id: BE*BEC*E041503001, "+
		"status: AVAILABLE, capabilities: [1 items], connectors: [1 items], "+
		"floor_level: -1, physical_reference: 3, last_updated: "+updated+"}")
}

func TestNewEVSE_ChecksTheFields(t *testing.T) {
	t.Parallel()

	fields := evseFields(t, evseUid)
	fields.Status, fields.Connectors = "OPEN", nil
	fields.Capabilities = []ocpi230types.Capability{"\n"}
	fields.ParkingRestrictions = []ocpi230types.ParkingRestriction{"\n"}

	_, err := ocpi230types.NewEVSE(fields)
	checkErrors(t, err, "status", "capabilities[0]", "connectors"+empty,
		"parking_restrictions[0]")
}

func TestNewEVSE_NeedsUniqueConnectorIds(t *testing.T) {
	t.Parallel()

	fields := evseFields(t, evseUid)
	fields.Connectors = nil

	for _, identifier := range []string{"a", "b", "A", "a"} {
		fields.Connectors = append(fields.Connectors, create(
			t, ocpi230types.NewConnector, connectorFields(t, identifier),
		))
	}

	_, err := ocpi230types.NewEVSE(fields)
	checkErrors(t, err, "connectors[2].id", "connectors[3].id")
}
