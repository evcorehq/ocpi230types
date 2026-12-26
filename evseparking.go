package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*EVSEParking)(nil)

// EVSEParkingFields holds the fields of an [EVSEParking]. Create each value
// with its own constructor. A nil pointer leaves an optional field out.
type EVSEParkingFields struct {
	// ParkingId is parking_id, CiString[36], required: "The ID of the
	// Parking." It is the id of an item of parking_places in the same
	// Location.
	ParkingId CiString36
	// EvsePosition is evse_position, [EVSEPosition], optional: "The position
	// of the EVSE relative to the parking space."
	EvsePosition *EVSEPosition
}

// EVSEParking is the OCPI 2.3.0 class EVSEParking: "A link between an EVSE and
// a Parking object."
//
// "The presence of an EVSEParking object in an EVSE indicates that a certain
// parking space can be used when charging at that EVSE."
//
// Do not compare two EVSEParking values with ==, because an optional field is
// a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, EVSEParking class.
type EVSEParking struct {
	parkingId    CiString36
	evsePosition *EVSEPosition
}

// NewEVSEParking creates an [EVSEParking].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] or [ErrInvalidValue] if EvsePosition is set to a value
//     that the spec does not list.
func NewEVSEParking(fields EVSEParkingFields) (EVSEParking, error) {
	err := checkOptionalEnum(
		"evse_position", fields.EvsePosition, ParseEVSEPosition,
	)
	if err != nil {
		return EVSEParking{}, err
	}

	return EVSEParking{
		parkingId:    fields.ParkingId,
		evsePosition: copyPointer(fields.EvsePosition),
	}, nil
}

// ParkingId returns the field parking_id.
func (e EVSEParking) ParkingId() CiString36 { return e.parkingId }

// EvsePosition returns a copy of the field evse_position, or nil if it is
// absent.
func (e EVSEParking) EvsePosition() *EVSEPosition {
	return copyPointer(e.evsePosition)
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (e EVSEParking) String() string {
	text := newClassText("EVSEParking")
	text.add("parking_id", e.parkingId)
	addOptional(text, "evse_position", e.evsePosition)

	return text.String()
}
