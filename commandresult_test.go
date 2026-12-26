//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestCommandResponse(t *testing.T) {
	t.Parallel()

	const seconds = 30

	fields := ocpi230types.CommandResponseFields{
		Result:  "",
		Timeout: seconds,
		Message: nil,
	}

	_, err := ocpi230types.NewCommandResponse(fields)
	checkErrors(t, err, "result"+empty)

	fields.Result = ocpi230types.CommandResponseTypeRejected
	checkString(t, create(t, ocpi230types.NewCommandResponse, fields),
		"CommandResponse{result: REJECTED, timeout: 30}")
}

func TestCommandResult(t *testing.T) {
	t.Parallel()

	fields := ocpi230types.CommandResultFields{
		Result:  "UNKNOWN_SESSION",
		Message: nil,
	}

	_, err := ocpi230types.NewCommandResult(fields)
	checkErrors(t, err, "result")

	fields.Result = ocpi230types.CommandResultTypeTimeout
	checkString(t, create(t, ocpi230types.NewCommandResult, fields),
		"CommandResult{result: TIMEOUT}")
}
