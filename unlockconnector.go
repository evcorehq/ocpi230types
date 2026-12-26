package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*UnlockConnector)(nil)

// UnlockConnectorFields holds the fields of an [UnlockConnector]. Create each
// value with its own constructor.
type UnlockConnectorFields struct {
	// ResponseUrl is response_url, URL, required: "URL that the CommandResult
	// POST should be sent to."
	ResponseUrl URL
	// LocationId is location_id, CiString(36), required: "Location.id of the
	// Location (belonging to the CPO this request is sent to) of which it is
	// requested to unlock the connector."
	LocationId CiString36
	// EvseUid is evse_uid, CiString(36), required: "EVSE.uid of the EVSE of
	// this Location of which it is requested to unlock the connector."
	EvseUid CiString36
	// ConnectorId is connector_id, CiString(36), required: "Connector.id of
	// the Connector of this Location of which it is requested to unlock."
	ConnectorId CiString36
}

// UnlockConnector is the OCPI 2.3.0 class UnlockConnector: a request to unlock
// a Connector.
//
// "The command UNLOCK_CONNECTOR may only be used by an operator or the eMSP.
// This command SHALL never be allowed to be sent directly by the EV-Driver."
//
// Spec: OCPI 2.3.0 Edition 2, Commands, UnlockConnector class.
type UnlockConnector struct {
	responseUrl URL
	locationId  CiString36
	evseUid     CiString36
	connectorId CiString36
}

// NewUnlockConnector creates an [UnlockConnector]. The spec states no rule
// between the fields, so the error is always nil.
func NewUnlockConnector(fields UnlockConnectorFields) (UnlockConnector, error) {
	return UnlockConnector{
		responseUrl: fields.ResponseUrl,
		locationId:  fields.LocationId,
		evseUid:     fields.EvseUid,
		connectorId: fields.ConnectorId,
	}, nil
}

// ResponseUrl returns the field response_url.
func (u UnlockConnector) ResponseUrl() URL { return u.responseUrl }

// LocationId returns the field location_id.
func (u UnlockConnector) LocationId() CiString36 { return u.locationId }

// EvseUid returns the field evse_uid.
func (u UnlockConnector) EvseUid() CiString36 { return u.evseUid }

// ConnectorId returns the field connector_id.
func (u UnlockConnector) ConnectorId() CiString36 { return u.connectorId }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (u UnlockConnector) String() string {
	text := newClassText("UnlockConnector")
	text.add("response_url", u.responseUrl)
	text.add("location_id", u.locationId)
	text.add("evse_uid", u.evseUid)
	text.add("connector_id", u.connectorId)

	return text.String()
}
