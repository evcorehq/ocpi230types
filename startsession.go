package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*StartSession)(nil)

// StartSessionFields holds the fields of a [StartSession]. Create each value
// with its own constructor. A nil pointer leaves an optional field out.
type StartSessionFields struct {
	// ResponseUrl is response_url, URL, required: "URL that the CommandResult
	// POST should be sent to."
	ResponseUrl URL
	// Token is token, [Token], required: "Token object the Charge Point has
	// to use to start a new session. The Token provided in this request is
	// authorized by the eMSP."
	Token Token
	// LocationId is location_id, CiString(36), required: "Location.id of the
	// Location (belonging to the CPO this request is sent to) on which a
	// session is to be started."
	LocationId CiString36
	// EvseUid is evse_uid, CiString(36), optional: "Optional EVSE.uid of the
	// EVSE of this Location on which a session is to be started. Required
	// when connector_id is set."
	EvseUid *CiString36
	// ConnectorId is connector_id, CiString(36), optional: "Optional
	// Connector.id of the Connector of the EVSE on which a session is to be
	// started. This field is required when the capability:
	// START_SESSION_CONNECTOR_REQUIRED is set on the EVSE."
	ConnectorId *CiString36
	// AuthorizationReference is authorization_reference, CiString(36),
	// optional: "Reference to the authorization given by the eMSP, when
	// given, this reference will be provided in the relevant Session and/or
	// CDR."
	AuthorizationReference *CiString36
}

// StartSession is the OCPI 2.3.0 class StartSession: a request to start a
// session on a Location.
//
// "The eMSP provides a Token that has to be used by the Charge Point."
//
// Do not compare two StartSession values with ==, because an optional field is
// a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Commands, StartSession class.
type StartSession struct {
	responseUrl            URL
	token                  Token
	locationId             CiString36
	evseUid                *CiString36
	connectorId            *CiString36
	authorizationReference *CiString36
}

// NewStartSession creates a [StartSession].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if ConnectorId is set and EvseUid is nil.
func NewStartSession(fields StartSessionFields) (StartSession, error) {
	err := checkEVSEOfConnector(&fields)
	if err != nil {
		return StartSession{}, err
	}

	return StartSession{
		responseUrl:            fields.ResponseUrl,
		token:                  fields.Token,
		locationId:             fields.LocationId,
		evseUid:                copyPointer(fields.EvseUid),
		connectorId:            copyPointer(fields.ConnectorId),
		authorizationReference: copyPointer(fields.AuthorizationReference),
	}, nil
}

// checkEVSEOfConnector checks that a request for a Connector names its EVSE.
func checkEVSEOfConnector(fields *StartSessionFields) error {
	if fields.ConnectorId == nil || fields.EvseUid != nil {
		return nil
	}

	return inField("evse_uid", refused(
		identifierType, "", "Required when connector_id is set",
		"Commands, StartSession",
	))
}

// ResponseUrl returns the field response_url.
func (s StartSession) ResponseUrl() URL { return s.responseUrl }

// Token returns the field token.
func (s StartSession) Token() Token { return s.token }

// LocationId returns the field location_id.
func (s StartSession) LocationId() CiString36 { return s.locationId }

// EvseUid returns a copy of the field evse_uid, or nil if it is absent.
func (s StartSession) EvseUid() *CiString36 { return copyPointer(s.evseUid) }

// ConnectorId returns a copy of the field connector_id, or nil if it is
// absent.
func (s StartSession) ConnectorId() *CiString36 {
	return copyPointer(s.connectorId)
}

// AuthorizationReference returns a copy of the field authorization_reference,
// or nil if it is absent.
func (s StartSession) AuthorizationReference() *CiString36 {
	return copyPointer(s.authorizationReference)
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (s StartSession) String() string {
	text := newClassText("StartSession")
	text.add("response_url", s.responseUrl)
	text.add("token", s.token)
	text.add("location_id", s.locationId)
	addOptional(text, "evse_uid", s.evseUid)
	addOptional(text, "connector_id", s.connectorId)
	addOptional(text, "authorization_reference", s.authorizationReference)

	return text.String()
}
