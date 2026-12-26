package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*CommandResponse)(nil)

// CommandResponseFields holds the fields of a [CommandResponse]. Create each
// value with its own constructor.
type CommandResponseFields struct {
	// Result is result, [CommandResponseType], required: "Response from the
	// CPO on the command request."
	Result CommandResponseType
	// Timeout is timeout, int, required: "Timeout for this command in
	// seconds. When the Result is not received within this timeout, the eMSP
	// can assume that the message might never be send."
	Timeout int
	// Message is message, items of type [DisplayText], a list that can be
	// empty: "Human-readable description of the result (if one can be
	// provided), multiple languages can be provided."
	Message []DisplayText
}

// CommandResponse is the OCPI 2.3.0 class CommandResponse: the answer of a CPO
// to a command request.
//
// Spec: OCPI 2.3.0 Edition 2, Commands, CommandResponse class.
type CommandResponse struct {
	result  CommandResponseType
	timeout int
	message []DisplayText
}

// NewCommandResponse creates a [CommandResponse].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Result is empty.
//   - [ErrInvalidValue] if the spec does not list Result.
func NewCommandResponse(fields CommandResponseFields) (CommandResponse, error) {
	err := checkEnum(resultField, fields.Result, ParseCommandResponseType)
	if err != nil {
		return CommandResponse{}, err
	}

	return CommandResponse{
		result:  fields.Result,
		timeout: fields.Timeout,
		message: copyList(fields.Message),
	}, nil
}

// Result returns the field result.
func (c CommandResponse) Result() CommandResponseType { return c.result }

// Timeout returns the field timeout.
func (c CommandResponse) Timeout() int { return c.timeout }

// Message returns a copy of the field message, or nil if the list is empty.
func (c CommandResponse) Message() []DisplayText { return copyList(c.message) }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (c CommandResponse) String() string {
	text := newClassText("CommandResponse")
	text.add(resultField, c.result)
	text.addInt("timeout", c.timeout)
	text.addList("message", len(c.message))

	return text.String()
}
