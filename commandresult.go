package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*CommandResult)(nil)

// resultField is the spec name of the field with the result of a request.
const resultField = "result"

// CommandResultFields holds the fields of a [CommandResult]. Create each value
// with its own constructor.
type CommandResultFields struct {
	// Result is result, [CommandResultType], required: "Result of the command
	// request as sent by the Charge Point to the CPO."
	Result CommandResultType
	// Message is message, items of type [DisplayText], a list that can be
	// empty: "Human-readable description of the reason (if one can be
	// provided), multiple languages can be provided."
	Message []DisplayText
}

// CommandResult is the OCPI 2.3.0 class CommandResult: the result of a command
// at the Charge Point.
//
// Spec: OCPI 2.3.0 Edition 2, Commands, CommandResult class.
type CommandResult struct {
	result  CommandResultType
	message []DisplayText
}

// NewCommandResult creates a [CommandResult].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Result is empty.
//   - [ErrInvalidValue] if the spec does not list Result.
func NewCommandResult(fields CommandResultFields) (CommandResult, error) {
	err := checkEnum(resultField, fields.Result, ParseCommandResultType)
	if err != nil {
		return CommandResult{}, err
	}

	return CommandResult{
		result:  fields.Result,
		message: copyList(fields.Message),
	}, nil
}

// Result returns the field result.
func (c CommandResult) Result() CommandResultType { return c.result }

// Message returns a copy of the field message, or nil if the list is empty.
func (c CommandResult) Message() []DisplayText { return copyList(c.message) }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (c CommandResult) String() string {
	text := newClassText("CommandResult")
	text.add(resultField, c.result)
	text.addList("message", len(c.message))

	return text.String()
}
