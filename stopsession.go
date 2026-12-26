package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*StopSession)(nil)

// StopSessionFields holds the fields of a [StopSession]. Create each value
// with its own constructor.
type StopSessionFields struct {
	// ResponseUrl is response_url, URL, required: "URL that the CommandResult
	// POST should be sent to."
	ResponseUrl URL
	// SessionId is session_id, CiString(36), required: "Session.id of the
	// Session that is requested to be stopped."
	SessionId CiString36
}

// StopSession is the OCPI 2.3.0 class StopSession: a request to stop a
// session.
//
// Spec: OCPI 2.3.0 Edition 2, Commands, StopSession class.
type StopSession struct {
	responseUrl URL
	sessionId   CiString36
}

// NewStopSession creates a [StopSession]. The spec states no rule between the
// fields, so the error is always nil.
func NewStopSession(fields StopSessionFields) (StopSession, error) {
	return StopSession{
		responseUrl: fields.ResponseUrl,
		sessionId:   fields.SessionId,
	}, nil
}

// ResponseUrl returns the field response_url.
func (s StopSession) ResponseUrl() URL { return s.responseUrl }

// SessionId returns the field session_id.
func (s StopSession) SessionId() CiString36 { return s.sessionId }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (s StopSession) String() string {
	text := newClassText("StopSession")
	text.add("response_url", s.responseUrl)
	text.add("session_id", s.sessionId)

	return text.String()
}
