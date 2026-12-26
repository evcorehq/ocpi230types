package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CommandType("")

// CommandType is the OCPI 2.3.0 OpenEnum CommandType: "The command requested."
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Commands, CommandType OpenEnum.
type CommandType string

// The values of [CommandType] that OCPI 2.3.0 Edition 2 lists in Commands,
// CommandType OpenEnum.
const (
	// CommandTypeCancelReservation is "CANCEL_RESERVATION": "Request the
	// Charge Point to cancel a specific reservation."
	CommandTypeCancelReservation CommandType = "CANCEL_RESERVATION"
	// CommandTypeReserveNow is "RESERVE_NOW": "Request the Charge Point to
	// reserve a (specific) EVSE for a Token for a certain time, starting
	// now."
	CommandTypeReserveNow CommandType = "RESERVE_NOW"
	// CommandTypeStartSession is "START_SESSION": "Request the Charge Point
	// to start a transaction on the given EVSE/Connector."
	CommandTypeStartSession CommandType = "START_SESSION"
	// CommandTypeStopSession is "STOP_SESSION": "Request the Charge Point to
	// stop an ongoing session."
	CommandTypeStopSession CommandType = "STOP_SESSION"
	// CommandTypeUnlockConnector is "UNLOCK_CONNECTOR": "Request the Charge
	// Point to unlock the connector (if applicable). This functionality is
	// for help desk operators only!"
	CommandTypeUnlockConnector CommandType = "UNLOCK_CONNECTOR"
)

// IsKnown reports whether the spec lists the value.
func (c CommandType) IsKnown() bool {
	switch c {
	case CommandTypeCancelReservation, CommandTypeReserveNow,
		CommandTypeStartSession, CommandTypeStopSession,
		CommandTypeUnlockConnector:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CommandType) String() string { return string(c) }

// ParseCommandType returns the [CommandType] whose value is input. It accepts
// a value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseCommandType(input string) (CommandType, error) {
	return parseOpenEnum[CommandType](
		input, "CommandType", "Commands, CommandType",
	)
}
