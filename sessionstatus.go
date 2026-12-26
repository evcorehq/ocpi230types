package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = SessionStatus("")

// SessionStatus is the OCPI 2.3.0 enum SessionStatus: "Defines the state of a
// session."
//
// Spec: OCPI 2.3.0 Edition 2, Sessions, SessionStatus enum.
type SessionStatus string

// The values of [SessionStatus], as OCPI 2.3.0 Edition 2 lists them in
// Sessions, SessionStatus enum.
const (
	// SessionStatusActive is "ACTIVE": "The session has been accepted and is
	// active. All pre-conditions were met: Communication between EV and EVSE
	// (for example: cable plugged in correctly), EV or driver is authorized.
	// EV is being charged, or can be charged."
	SessionStatusActive SessionStatus = "ACTIVE"
	// SessionStatusCompleted is "COMPLETED": "The session has been finished
	// successfully. No more modifications will be made to the Session object
	// using this state."
	SessionStatusCompleted SessionStatus = "COMPLETED"
	// SessionStatusInvalid is "INVALID": "The Session object using this state
	// is declared invalid and will not be billed."
	SessionStatusInvalid SessionStatus = "INVALID"
	// SessionStatusPending is "PENDING": "The session is pending, it has not
	// yet started. Not all pre-conditions are met. This is the initial state.
	// The session might never become an _active_ session."
	SessionStatusPending SessionStatus = "PENDING"
	// SessionStatusReservation is "RESERVATION": "The session is started due
	// to a reservation, charging has not yet started. The session might never
	// become an _active_ session."
	SessionStatusReservation SessionStatus = "RESERVATION"
)

// IsValid reports whether the spec lists the value.
func (s SessionStatus) IsValid() bool {
	switch s {
	case SessionStatusActive, SessionStatusCompleted, SessionStatusInvalid,
		SessionStatusPending, SessionStatusReservation:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (s SessionStatus) String() string { return string(s) }

// ParseSessionStatus returns the [SessionStatus] whose value is exactly input.
// The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseSessionStatus(input string) (SessionStatus, error) {
	return parseEnum[SessionStatus](
		input, "SessionStatus", "Sessions, SessionStatus",
	)
}
