package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = VehicleType("")

// VehicleType is the OCPI 2.3.0 OpenEnum VehicleType: "A categorization of
// vehicles to indicate which type of vehicles can use a certain EVSE."
//
// The UNECE codes come from the same table.
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, VehicleType OpenEnum.
type VehicleType string

// The values of [VehicleType] that OCPI 2.3.0 Edition 2 lists in Locations,
// VehicleType OpenEnum.
const (
	// VehicleTypeMotorcycle is "MOTORCYCLE": "A motorcycle". Approximate
	// UNECE code: L.
	VehicleTypeMotorcycle VehicleType = "MOTORCYCLE"
	// VehicleTypePersonalVehicle is "PERSONAL_VEHICLE": "A personal vehicle,
	// a passenger car". Approximate UNECE code: M1.
	VehicleTypePersonalVehicle VehicleType = "PERSONAL_VEHICLE"
	// VehicleTypePersonalVehicleWithTrailer is
	// "PERSONAL_VEHICLE_WITH_TRAILER": "A personal vehicle with a trailer
	// attached". Approximate UNECE code: M1 + O.
	VehicleTypePersonalVehicleWithTrailer VehicleType = "PERSONAL_VEHICLE_WITH_TRAILER"
	// VehicleTypeVan is "VAN": "A light-duty van with a height smaller than
	// 275 cm". Approximate UNECE code: N1.
	VehicleTypeVan VehicleType = "VAN"
	// VehicleTypeSemiTractor is "SEMI_TRACTOR": "A heavy-duty tractor unit
	// without a trailer". Approximate UNECE code: T.
	VehicleTypeSemiTractor VehicleType = "SEMI_TRACTOR"
	// VehicleTypeRigid is "RIGID": "A heavy-duty truck without an
	// articulation point". Approximate UNECE code: N2 (under 12 tonnes) / N3
	// (over 12 tonnes).
	VehicleTypeRigid VehicleType = "RIGID"
	// VehicleTypeTruckWithTrailer is "TRUCK_WITH_TRAILER": "A heavy-duty
	// truck (tractor or rigid) with a trailer attached". Approximate UNECE
	// code: N2/N3 + O.
	VehicleTypeTruckWithTrailer VehicleType = "TRUCK_WITH_TRAILER"
	// VehicleTypeBus is "BUS": "A bus or a motor coach." Approximate UNECE
	// code: M2 (under 5 tonnes) / M3 (over 5 tonnes).
	VehicleTypeBus VehicleType = "BUS"
	// VehicleTypeDisabled is "DISABLED": "A vehicle with a permit for parking
	// spaces for people with disabilities". Approximate UNECE code: M1
	// (assuming that these are typically based on personal vehicles).
	VehicleTypeDisabled VehicleType = "DISABLED"
)

// IsKnown reports whether the spec lists the value.
func (v VehicleType) IsKnown() bool {
	switch v {
	case VehicleTypeMotorcycle, VehicleTypePersonalVehicle,
		VehicleTypePersonalVehicleWithTrailer, VehicleTypeVan,
		VehicleTypeSemiTractor, VehicleTypeRigid, VehicleTypeTruckWithTrailer,
		VehicleTypeBus, VehicleTypeDisabled:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (v VehicleType) String() string { return string(v) }

// ParseVehicleType returns the [VehicleType] whose value is input. It accepts
// a value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseVehicleType(input string) (VehicleType, error) {
	return parseOpenEnum[VehicleType](
		input, "VehicleType", "Locations, VehicleType",
	)
}
