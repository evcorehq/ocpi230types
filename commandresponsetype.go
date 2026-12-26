package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CommandResponseType("")

// CommandResponseType is the OCPI 2.3.0 enum CommandResponseType: "Response to
// the command request from the eMSP to the CPO."
//
// Spec: OCPI 2.3.0 Edition 2, Commands, CommandResponseType enum.
type CommandResponseType string

// The values of [CommandResponseType], as OCPI 2.3.0 Edition 2 lists them in
// Commands, CommandResponseType enum.
const (
	// CommandResponseTypeNotSupported is "NOT_SUPPORTED": "The requested
	// command is not supported by this CPO, Charge Point, EVSE etc."
	CommandResponseTypeNotSupported CommandResponseType = "NOT_SUPPORTED"
	// CommandResponseTypeRejected is "REJECTED": "Command request rejected by
	// the CPO. (Session might not be from a customer of the eMSP that send
	// this request)".
	CommandResponseTypeRejected CommandResponseType = "REJECTED"
	// CommandResponseTypeAccepted is "ACCEPTED": "Command request accepted by
	// the CPO."
	CommandResponseTypeAccepted CommandResponseType = "ACCEPTED"
	// CommandResponseTypeUnknownSession is "UNKNOWN_SESSION": "The Session in
	// the requested command is not known by this CPO."
	CommandResponseTypeUnknownSession CommandResponseType = "UNKNOWN_SESSION"
)

// IsValid reports whether the spec lists the value.
func (c CommandResponseType) IsValid() bool {
	switch c {
	case CommandResponseTypeNotSupported, CommandResponseTypeRejected,
		CommandResponseTypeAccepted, CommandResponseTypeUnknownSession:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CommandResponseType) String() string { return string(c) }

// ParseCommandResponseType returns the [CommandResponseType] whose value is
// exactly input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseCommandResponseType(input string) (CommandResponseType, error) {
	return parseEnum[CommandResponseType](
		input, "CommandResponseType", "Commands, CommandResponseType",
	)
}
