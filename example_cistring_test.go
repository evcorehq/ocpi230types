//go:build !functional && !integration

package ocpi230types_test

import (
	"fmt"

	"github.com/evcorehq/ocpi230types"
)

func ExampleCiString3_Equal() {
	stored, err := ocpi230types.NewCiString3("TNM")
	if err != nil {
		fmt.Println(err)
	}

	received, err := ocpi230types.NewCiString3("tnm")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(stored.Equal(received))

	_, err = ocpi230types.NewCiString3("TNMX")
	fmt.Println(err)
	// Output:
	// true
	// invalid value (4 bytes): at most 3 characters are allowed (CiString(3); OCPI 2.3.0, Types, CiString)
}
