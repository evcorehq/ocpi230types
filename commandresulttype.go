package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CommandResultType("")

// CommandResultType is the OCPI 2.3.0 enum CommandResultType: "Result of the
// command that was sent to the Charge Point."
//
// Spec: OCPI 2.3.0 Edition 2, Commands, CommandResultType enum.
type CommandResultType string

// The values of [CommandResultType], as OCPI 2.3.0 Edition 2 lists them in
// Commands, CommandResultType enum.
const (
	// CommandResultTypeAccepted is "ACCEPTED": "Command request accepted by
	// the Charge Point."
	CommandResultTypeAccepted CommandResultType = "ACCEPTED"
	// CommandResultTypeCanceledReservation is "CANCELED_RESERVATION": "The
	// Reservation has been canceled by the CPO."
	CommandResultTypeCanceledReservation CommandResultType = "CANCELED_RESERVATION"
	// CommandResultTypeEvseOccupied is "EVSE_OCCUPIED": "EVSE is currently
	// occupied, another session is ongoing. Cannot start a new session".
	CommandResultTypeEvseOccupied CommandResultType = "EVSE_OCCUPIED"
	// CommandResultTypeEvseInoperative is "EVSE_INOPERATIVE": "EVSE is
	// currently inoperative or faulted."
	CommandResultTypeEvseInoperative CommandResultType = "EVSE_INOPERATIVE"
	// CommandResultTypeFailed is "FAILED": "Execution of the command failed
	// at the Charge Point."
	CommandResultTypeFailed CommandResultType = "FAILED"
	// CommandResultTypeNotSupported is "NOT_SUPPORTED": "The requested
	// command is not supported by this Charge Point, EVSE etc."
	CommandResultTypeNotSupported CommandResultType = "NOT_SUPPORTED"
	// CommandResultTypeRejected is "REJECTED": "Command request rejected by
	// the Charge Point."
	CommandResultTypeRejected CommandResultType = "REJECTED"
	// CommandResultTypeTimeout is "TIMEOUT": "Command request timeout, no
	// response received from the Charge Point in a reasonable time."
	CommandResultTypeTimeout CommandResultType = "TIMEOUT"
	// CommandResultTypeUnknownReservation is "UNKNOWN_RESERVATION": "The
	// Reservation in the requested command is not known by this Charge
	// Point."
	CommandResultTypeUnknownReservation CommandResultType = "UNKNOWN_RESERVATION"
)

// IsValid reports whether the spec lists the value.
func (c CommandResultType) IsValid() bool {
	switch c {
	case CommandResultTypeAccepted, CommandResultTypeCanceledReservation,
		CommandResultTypeEvseOccupied, CommandResultTypeEvseInoperative,
		CommandResultTypeFailed, CommandResultTypeNotSupported,
		CommandResultTypeRejected, CommandResultTypeTimeout,
		CommandResultTypeUnknownReservation:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CommandResultType) String() string { return string(c) }

// ParseCommandResultType returns the [CommandResultType] whose value is
// exactly input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseCommandResultType(input string) (CommandResultType, error) {
	return parseEnum[CommandResultType](
		input, "CommandResultType", "Commands, CommandResultType",
	)
}
