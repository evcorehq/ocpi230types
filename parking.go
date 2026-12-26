package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Parking)(nil)

// vehicleTypesField is the spec name of the field with the vehicle types.
const vehicleTypesField = "vehicle_types"

// ParkingFields holds the fields of a [Parking]. Create each value with its
// own constructor. A nil pointer leaves an optional field out.
type ParkingFields struct {
	// Id is id, CiString[36], required: "The identifier for this parking
	// space. The value of this field MUST be unique among all Parking objects
	// in the same Location object."
	Id CiString36
	// PhysicalReference is physical_reference, String[12], optional: "A
	// string identifier for the parking place that is physically visible
	// on-site to drivers using the parking space. This could be a short
	// identifier painted on the surface of a parking place in a parking
	// garage for example."
	PhysicalReference *String12
	// VehicleTypes is vehicle_types, items of type [VehicleType], a list with
	// at least one item: "The vehicle types that the parking is designed to
	// accommodate."
	VehicleTypes []VehicleType
	// MaxVehicleWeight is max_vehicle_weight, number, optional: "The maximum
	// vehicle weight that can park at the EVSE, in kilograms."
	MaxVehicleWeight *Number
	// MaxVehicleHeight is max_vehicle_height, number, optional: "The maximum
	// vehicle height that can park at the EVSE, in centimeters."
	MaxVehicleHeight *Number
	// MaxVehicleLength is max_vehicle_length, number, optional: "The maximum
	// vehicle length that can park at the EVSE, in centimeters."
	MaxVehicleLength *Number
	// MaxVehicleWidth is max_vehicle_width, number, optional: "The maximum
	// vehicle width that can park at the EVSE, in centimeters."
	MaxVehicleWidth *Number
	// ParkingSpaceLength is parking_space_length, number, optional: "The
	// length of the parking space, in centimeters."
	ParkingSpaceLength *Number
	// ParkingSpaceWidth is parking_space_width, number, optional: "The width
	// of the parking space, in centimeters."
	ParkingSpaceWidth *Number
	// DangerousGoodsAllowed is dangerous_goods_allowed, boolean, optional:
	// "Whether vehicles loaded with dangerous substances are allowed to park
	// at the EVSE."
	DangerousGoodsAllowed *bool
	// Direction is direction, [ParkingDirection], optional: "The direction in
	// which the vehicle is to be parked next to the EVSE."
	Direction *ParkingDirection
	// DriveThrough is drive_through, boolean, optional: "Whether a vehicle
	// can stop, charge, and proceed without reversing into or out of a
	// parking space. This should only be set to true if driving through is
	// possible for all vehicle types listed in the vehicle_types field."
	DriveThrough *bool
	// RestrictedToType is restricted_to_type, boolean, required: "Whether it
	// is forbidden for vehicles of a type not listed in vehicle_types to park
	// at the EVSE, even if they can physically park there safely."
	RestrictedToType bool
	// ReservationRequired is reservation_required, boolean, required:
	// "Whether a reservation is required for parking at the EVSE."
	ReservationRequired bool
	// TimeLimit is time_limit, number, optional: "A time limit. If this field
	// is present, vehicles may not park in this parking longer than this
	// number of minutes."
	TimeLimit *Number
	// Roofed is roofed, boolean, optional: "Whether the vehicle will be
	// parked under a roof while charging."
	Roofed *bool
	// Images is images, items of type [Image], a list that can be empty:
	// "Photos of the parking space at the EVSE. At least one photograph
	// should be provided if the value of vehicle_types includes the DISABLED
	// vehicle type."
	Images []Image
	// Lighting is lighting, boolean, optional: "Whether the parking space for
	// the EVSE is lit by artificial lighting."
	Lighting *bool
	// RefrigerationOutlet is refrigeration_outlet, boolean, optional:
	// "Whether a power outlet is available to power a transport truck's load
	// refrigeration while the vehicle is parked."
	RefrigerationOutlet *bool
	// Standards is standards, items of type CiString[36], a list that can be
	// empty: "A list of standards that the parking space conforms to, e.g.
	// PAS 1899 for parking for people with disabilities."
	Standards []CiString36
	// ApdsReference is apds_reference, CiString, optional: "Reference to an
	// Alliance for Parking Data Standards (APDS) element describing this
	// parking. The referenced element may be a Place, Space or other
	// hierarchy element defined by APDS."
	ApdsReference *CiString
}

// Parking is the OCPI 2.3.0 class Parking: "Describes a parking space that a
// vehicle can be parked in while charging."
//
// The spec says that the sizes and dangerous_goods_allowed "should be provided
// unless the value of the vehicle_types field contains no values other than
// PERSONAL_VEHICLE or MOTORCYCLE". It also says that a place for DISABLED
// "should" have a photograph. The constructor checks neither, because the spec
// does not require them.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Parking class.
type Parking struct {
	id                    CiString36
	physicalReference     *String12
	vehicleTypes          []VehicleType
	maxVehicleWeight      *Number
	maxVehicleHeight      *Number
	maxVehicleLength      *Number
	maxVehicleWidth       *Number
	parkingSpaceLength    *Number
	parkingSpaceWidth     *Number
	dangerousGoodsAllowed *bool
	direction             *ParkingDirection
	driveThrough          *bool
	restrictedToType      bool
	reservationRequired   bool
	timeLimit             *Number
	roofed                *bool
	images                []Image
	lighting              *bool
	refrigerationOutlet   *bool
	standards             []CiString36
	apdsReference         *CiString
}

// NewParking creates a [Parking].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if VehicleTypes is empty.
//   - [ErrInvalidValue] if an item of VehicleTypes is not text that
//     [ParseVehicleType] accepts.
//   - ErrEmptyValue or ErrInvalidValue if Direction is set to a value that the
//     spec does not list.
func NewParking(fields ParkingFields) (Parking, error) {
	err := errors.Join(
		checkNotEmpty(
			vehicleTypesField, "VehicleType", "Locations, Parking",
			len(fields.VehicleTypes),
		),
		checkEnums(vehicleTypesField, fields.VehicleTypes, ParseVehicleType),
		checkOptionalEnum("direction", fields.Direction, ParseParkingDirection),
	)
	if err != nil {
		return Parking{}, err
	}

	return Parking{
		id:                    fields.Id,
		physicalReference:     copyPointer(fields.PhysicalReference),
		vehicleTypes:          copyList(fields.VehicleTypes),
		maxVehicleWeight:      copyPointer(fields.MaxVehicleWeight),
		maxVehicleHeight:      copyPointer(fields.MaxVehicleHeight),
		maxVehicleLength:      copyPointer(fields.MaxVehicleLength),
		maxVehicleWidth:       copyPointer(fields.MaxVehicleWidth),
		parkingSpaceLength:    copyPointer(fields.ParkingSpaceLength),
		parkingSpaceWidth:     copyPointer(fields.ParkingSpaceWidth),
		dangerousGoodsAllowed: copyPointer(fields.DangerousGoodsAllowed),
		direction:             copyPointer(fields.Direction),
		driveThrough:          copyPointer(fields.DriveThrough),
		restrictedToType:      fields.RestrictedToType,
		reservationRequired:   fields.ReservationRequired,
		timeLimit:             copyPointer(fields.TimeLimit),
		roofed:                copyPointer(fields.Roofed),
		images:                copyList(fields.Images),
		lighting:              copyPointer(fields.Lighting),
		refrigerationOutlet:   copyPointer(fields.RefrigerationOutlet),
		standards:             copyList(fields.Standards),
		apdsReference:         copyPointer(fields.ApdsReference),
	}, nil
}

// Id returns the field id.
func (p Parking) Id() CiString36 { return p.id }

// PhysicalReference returns a copy of the field physical_reference, or nil if
// it is absent.
func (p Parking) PhysicalReference() *String12 {
	return copyPointer(p.physicalReference)
}

// VehicleTypes returns a copy of the field vehicle_types.
func (p Parking) VehicleTypes() []VehicleType {
	return copyList(p.vehicleTypes)
}

// MaxVehicleWeight returns a copy of the field max_vehicle_weight, or nil if
// it is absent.
func (p Parking) MaxVehicleWeight() *Number {
	return copyPointer(p.maxVehicleWeight)
}

// MaxVehicleHeight returns a copy of the field max_vehicle_height, or nil if
// it is absent.
func (p Parking) MaxVehicleHeight() *Number {
	return copyPointer(p.maxVehicleHeight)
}

// MaxVehicleLength returns a copy of the field max_vehicle_length, or nil if
// it is absent.
func (p Parking) MaxVehicleLength() *Number {
	return copyPointer(p.maxVehicleLength)
}

// MaxVehicleWidth returns a copy of the field max_vehicle_width, or nil if it
// is absent.
func (p Parking) MaxVehicleWidth() *Number {
	return copyPointer(p.maxVehicleWidth)
}

// ParkingSpaceLength returns a copy of the field parking_space_length, or nil
// if it is absent.
func (p Parking) ParkingSpaceLength() *Number {
	return copyPointer(p.parkingSpaceLength)
}

// ParkingSpaceWidth returns a copy of the field parking_space_width, or nil if
// it is absent.
func (p Parking) ParkingSpaceWidth() *Number {
	return copyPointer(p.parkingSpaceWidth)
}

// DangerousGoodsAllowed returns a copy of the field dangerous_goods_allowed,
// or nil if it is absent.
func (p Parking) DangerousGoodsAllowed() *bool {
	return copyPointer(p.dangerousGoodsAllowed)
}

// Direction returns a copy of the field direction, or nil if it is absent.
func (p Parking) Direction() *ParkingDirection {
	return copyPointer(p.direction)
}

// DriveThrough returns a copy of the field drive_through, or nil if it is
// absent.
func (p Parking) DriveThrough() *bool { return copyPointer(p.driveThrough) }

// RestrictedToType returns the field restricted_to_type.
func (p Parking) RestrictedToType() bool { return p.restrictedToType }

// ReservationRequired returns the field reservation_required.
func (p Parking) ReservationRequired() bool { return p.reservationRequired }

// TimeLimit returns a copy of the field time_limit, or nil if it is absent.
func (p Parking) TimeLimit() *Number { return copyPointer(p.timeLimit) }

// Roofed returns a copy of the field roofed, or nil if it is absent.
func (p Parking) Roofed() *bool { return copyPointer(p.roofed) }

// Images returns a copy of the field images, or nil if the list is empty.
func (p Parking) Images() []Image { return copyList(p.images) }

// Lighting returns a copy of the field lighting, or nil if it is absent.
func (p Parking) Lighting() *bool { return copyPointer(p.lighting) }

// RefrigerationOutlet returns a copy of the field refrigeration_outlet, or nil
// if it is absent.
func (p Parking) RefrigerationOutlet() *bool {
	return copyPointer(p.refrigerationOutlet)
}

// Standards returns a copy of the field standards, or nil if the list is
// empty.
func (p Parking) Standards() []CiString36 { return copyList(p.standards) }

// ApdsReference returns a copy of the field apds_reference, or nil if it is
// absent.
func (p Parking) ApdsReference() *CiString {
	return copyPointer(p.apdsReference)
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (p Parking) String() string {
	text := newClassText("Parking")
	text.add("id", p.id)
	addOptional(text, "physical_reference", p.physicalReference)
	text.addList(vehicleTypesField, len(p.vehicleTypes))
	addOptional(text, "max_vehicle_weight", p.maxVehicleWeight)
	addOptional(text, "max_vehicle_height", p.maxVehicleHeight)
	addOptional(text, "max_vehicle_length", p.maxVehicleLength)
	addOptional(text, "max_vehicle_width", p.maxVehicleWidth)
	addOptional(text, "parking_space_length", p.parkingSpaceLength)
	addOptional(text, "parking_space_width", p.parkingSpaceWidth)
	text.addOptionalBool("dangerous_goods_allowed", p.dangerousGoodsAllowed)
	addOptional(text, "direction", p.direction)
	text.addOptionalBool("drive_through", p.driveThrough)
	text.addBool("restricted_to_type", p.restrictedToType)
	text.addBool("reservation_required", p.reservationRequired)
	addOptional(text, "time_limit", p.timeLimit)
	text.addOptionalBool("roofed", p.roofed)
	text.addList("images", len(p.images))
	text.addOptionalBool("lighting", p.lighting)
	text.addOptionalBool("refrigeration_outlet", p.refrigerationOutlet)
	text.addList("standards", len(p.standards))
	addOptional(text, "apds_reference", p.apdsReference)

	return text.String()
}
