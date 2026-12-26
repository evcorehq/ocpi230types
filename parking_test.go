//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// parkingFields returns the required fields of a Parking with this identifier.
func parkingFields(
	t *testing.T, identifier string,
) ocpi230types.ParkingFields {
	t.Helper()

	return ocpi230types.ParkingFields{
		Id:                create(t, ocpi230types.NewCiString36, identifier),
		PhysicalReference: nil,
		VehicleTypes: []ocpi230types.VehicleType{
			ocpi230types.VehicleTypePersonalVehicle,
		},
		MaxVehicleWeight:      nil,
		MaxVehicleHeight:      nil,
		MaxVehicleLength:      nil,
		MaxVehicleWidth:       nil,
		ParkingSpaceLength:    nil,
		ParkingSpaceWidth:     nil,
		DangerousGoodsAllowed: nil,
		Direction:             nil,
		DriveThrough:          nil,
		RestrictedToType:      false,
		ReservationRequired:   true,
		TimeLimit:             nil,
		Roofed:                nil,
		Images:                nil,
		Lighting:              nil,
		RefrigerationOutlet:   nil,
		Standards:             nil,
		ApdsReference:         nil,
	}
}

func TestParking(t *testing.T) {
	t.Parallel()

	minutes := create(t, ocpi230types.NewNumber, "120")
	fields := parkingFields(t, "P1")
	fields.TimeLimit = &minutes
	fields.Roofed = new(false)
	fields.Direction = new(ocpi230types.ParkingDirectionAngle)
	parking := create(t, ocpi230types.NewParking, fields)

	const want = "Parking{id: P1, vehicle_types: [1 items], " +
		"direction: ANGLE, restricted_to_type: false, " +
		"reservation_required: true, time_limit: 120, roofed: false}"

	// Nobody can change the class through a list or a pointer.
	clear(fields.VehicleTypes)

	*parking.Roofed() = true

	if parking.VehicleTypes()[first] !=
		ocpi230types.VehicleTypePersonalVehicle {
		t.Errorf("got %v", parking.VehicleTypes())
	}

	checkString(t, parking, want)
}

func TestNewParking_ChecksTheFields(t *testing.T) {
	t.Parallel()

	fields := parkingFields(t, "P1")
	fields.VehicleTypes = nil
	fields.Direction = new(ocpi230types.ParkingDirection("UP"))

	_, err := ocpi230types.NewParking(fields)
	checkErrors(t, err, "vehicle_types"+empty, "direction")

	fields.VehicleTypes = []ocpi230types.VehicleType{"\n"}

	_, err = ocpi230types.NewParking(fields)
	checkErrors(t, err, "vehicle_types[0]", "direction")
}
