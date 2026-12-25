//go:build !functional && !integration

package ocpi230types_test

import (
	"fmt"

	"github.com/evcorehq/ocpi230types"
)

func ExampleParseRole() {
	role, err := ocpi230types.ParseRole("CPO")
	fmt.Println(role, err)

	_, err = ocpi230types.ParseRole("HUB")
	fmt.Println(err)
	// Output:
	// CPO <nil>
	// invalid value (3 bytes): the value must be one that the enum lists (Role; OCPI 2.3.0, Types, Role)
}
