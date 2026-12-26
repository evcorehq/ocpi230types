//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestCommands_ShowTheirFields(t *testing.T) {
	t.Parallel()

	response := create(t, ocpi230types.NewURL, resultURL)
	identifier := create(t, ocpi230types.NewCiString36, "X1")

	checkString(t, create(t, ocpi230types.NewCancelReservation,
		ocpi230types.CancelReservationFields{
			ResponseUrl:   response,
			ReservationId: identifier,
		}), "CancelReservation{response_url: "+resultURL+
		", reservation_id: X1}")
	checkString(t, create(t, ocpi230types.NewStopSession,
		ocpi230types.StopSessionFields{
			ResponseUrl: response,
			SessionId:   identifier,
		}), "StopSession{response_url: "+resultURL+", session_id: X1}")
	checkString(t, create(t, ocpi230types.NewUnlockConnector,
		ocpi230types.UnlockConnectorFields{
			ResponseUrl: response,
			LocationId:  identifier,
			EvseUid:     identifier,
			ConnectorId: identifier,
		}), "UnlockConnector{response_url: "+resultURL+
		", location_id: X1, evse_uid: X1, connector_id: X1}")
}
