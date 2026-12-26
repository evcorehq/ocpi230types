package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EVSE)(nil)

// connectorsField is the spec name of the field with the connectors.
const connectorsField = "connectors"

// EVSEFields holds the fields of an [EVSE]. Create each value with its own
// constructor. A nil pointer leaves an optional field out.
type EVSEFields struct {
	// Uid is uid, CiString(36), required: "Uniquely identifies the EVSE
	// within the CPOs platform (and suboperator platforms). This field can
	// never be changed, modified or renamed. This is the 'technical'
	// identification of the EVSE, not to be used as 'human readable'
	// identification, use the field evse_id for that."
	Uid CiString36
	// EvseId is evse_id, CiString(48), optional: "Compliant with the
	// following specification for EVSE ID: "E-mobility ID-codes: the purpose
	// of IDs, ID usage and ID format"
	// (https://evroaming.org/contract-evse-ids/)." The constructor does not
	// check that format.
	EvseId *CiString48
	// Status is status, [Status], required: "Indicates the current status of
	// the EVSE."
	Status Status
	// StatusSchedule is status_schedule, items of type [StatusSchedule], a
	// list that can be empty: "Indicates a planned status update of the
	// EVSE."
	StatusSchedule []StatusSchedule
	// Capabilities is capabilities, items of type [Capability], a list that
	// can be empty: "List of functionalities that the EVSE is capable of."
	Capabilities []Capability
	// Connectors is connectors, items of type [Connector], a list with at
	// least one item: "List of available connectors on the EVSE."
	Connectors []Connector
	// FloorLevel is floor_level, string(4), optional: "Level on which the
	// Charge Point is located (in garage buildings) in the locally displayed
	// numbering scheme."
	FloorLevel *String4
	// Coordinates is coordinates, [GeoLocation], optional: "Coordinates of
	// the EVSE."
	Coordinates *GeoLocation
	// PhysicalReference is physical_reference, string(16), optional: "A
	// number/string printed on the outside of the EVSE for visual
	// identification."
	PhysicalReference *String16
	// Directions is directions, items of type [DisplayText], a list that can
	// be empty: "Multi-language human-readable directions when more detailed
	// information on how to reach the EVSE from the _Location_ is required."
	Directions []DisplayText
	// ParkingRestrictions is parking_restrictions, items of type
	// [ParkingRestriction], a list that can be empty: "All applicable
	// restrictions on who can charge at the EVSE, apart from those related to
	// the vehicle type."
	ParkingRestrictions []ParkingRestriction
	// Parking is parking, items of type [EVSEParking], a list that can be
	// empty: "References to the parking space or spaces that can be used by
	// vehicles charging at this EVSE."
	Parking []EVSEParking
	// Images is images, items of type [Image], a list that can be empty:
	// "Links to images related to the EVSE such as photos or logos."
	Images []Image
	// AcceptedServiceProviders is accepted_service_providers, items of type
	// String[50], a list that can be empty: "A list of the names of the eMSPs
	// offering contract-based payment options that are accepted at this EVSE.
	// +".
	AcceptedServiceProviders []String50
	// LastUpdated is last_updated, DateTime, required: "Timestamp when this
	// EVSE or one of its Connectors was last updated (or created)."
	LastUpdated DateTime
}

// EVSE is the OCPI 2.3.0 class EVSE: "The EVSE object describes the part that
// controls the power supply to a single EV in a single session."
//
// "It always belongs to a Location object."
//
// Spec: OCPI 2.3.0 Edition 2, Locations, EVSE class.
type EVSE struct {
	uid                      CiString36
	evseId                   *CiString48
	status                   Status
	statusSchedule           []StatusSchedule
	capabilities             []Capability
	connectors               []Connector
	floorLevel               *String4
	coordinates              *GeoLocation
	physicalReference        *String16
	directions               []DisplayText
	parkingRestrictions      []ParkingRestriction
	parking                  []EVSEParking
	images                   []Image
	acceptedServiceProviders []String50
	lastUpdated              DateTime
}

// NewEVSE creates an [EVSE].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Status or Connectors is empty.
//   - [ErrInvalidValue] if the spec does not list Status, or an item of
//     ParkingRestrictions is not text that [ParseParkingRestriction] accepts.
//   - ErrInvalidValue if an item of Capabilities is not text that
//     [ParseCapability] accepts.
//   - ErrInvalidValue if two Connectors have the same id. The comparison
//     ignores case.
func NewEVSE(fields EVSEFields) (EVSE, error) {
	const section = "Locations, EVSE"

	err := errors.Join(
		checkEnum("status", fields.Status, ParseStatus),
		checkEnums("capabilities", fields.Capabilities, ParseCapability),
		checkNotEmpty(
			connectorsField, "Connector", section, len(fields.Connectors),
		),
		checkUnique(
			connectorsField, "id", fields.Connectors, Connector.Id, textRule{
				typeName: identifierType, section: "Locations, Connector",
				rule: "Two Connectors may have the same id as long as they " +
					"do not belong to the same EVSE object",
			},
		),
		checkEnums(
			"parking_restrictions", fields.ParkingRestrictions,
			ParseParkingRestriction,
		),
	)
	if err != nil {
		return EVSE{}, err
	}

	return EVSE{
		uid:                      fields.Uid,
		evseId:                   copyPointer(fields.EvseId),
		status:                   fields.Status,
		statusSchedule:           copyList(fields.StatusSchedule),
		capabilities:             copyList(fields.Capabilities),
		connectors:               copyList(fields.Connectors),
		floorLevel:               copyPointer(fields.FloorLevel),
		coordinates:              copyPointer(fields.Coordinates),
		physicalReference:        copyPointer(fields.PhysicalReference),
		directions:               copyList(fields.Directions),
		parkingRestrictions:      copyList(fields.ParkingRestrictions),
		parking:                  copyList(fields.Parking),
		images:                   copyList(fields.Images),
		acceptedServiceProviders: copyList(fields.AcceptedServiceProviders),
		lastUpdated:              fields.LastUpdated,
	}, nil
}

// Uid returns the field uid.
func (e EVSE) Uid() CiString36 { return e.uid }

// EvseId returns a copy of the field evse_id, or nil if it is absent.
func (e EVSE) EvseId() *CiString48 { return copyPointer(e.evseId) }

// Status returns the field status.
func (e EVSE) Status() Status { return e.status }

// StatusSchedule returns a copy of the field status_schedule, or nil if the
// list is empty.
func (e EVSE) StatusSchedule() []StatusSchedule {
	return copyList(e.statusSchedule)
}

// Capabilities returns a copy of the field capabilities, or nil if the list is
// empty.
func (e EVSE) Capabilities() []Capability { return copyList(e.capabilities) }

// Connectors returns a copy of the field connectors.
func (e EVSE) Connectors() []Connector { return copyList(e.connectors) }

// FloorLevel returns a copy of the field floor_level, or nil if it is absent.
func (e EVSE) FloorLevel() *String4 { return copyPointer(e.floorLevel) }

// Coordinates returns a copy of the field coordinates, or nil if it is absent.
func (e EVSE) Coordinates() *GeoLocation { return copyPointer(e.coordinates) }

// PhysicalReference returns a copy of the field physical_reference, or nil if
// it is absent.
func (e EVSE) PhysicalReference() *String16 {
	return copyPointer(e.physicalReference)
}

// Directions returns a copy of the field directions, or nil if the list is
// empty.
func (e EVSE) Directions() []DisplayText { return copyList(e.directions) }

// ParkingRestrictions returns a copy of the field parking_restrictions, or nil
// if the list is empty.
func (e EVSE) ParkingRestrictions() []ParkingRestriction {
	return copyList(e.parkingRestrictions)
}

// Parking returns a copy of the field parking, or nil if the list is empty.
func (e EVSE) Parking() []EVSEParking { return copyList(e.parking) }

// Images returns a copy of the field images, or nil if the list is empty.
func (e EVSE) Images() []Image { return copyList(e.images) }

// AcceptedServiceProviders returns a copy of the field
// accepted_service_providers, or nil if the list is empty.
func (e EVSE) AcceptedServiceProviders() []String50 {
	return copyList(e.acceptedServiceProviders)
}

// LastUpdated returns the field last_updated.
func (e EVSE) LastUpdated() DateTime { return e.lastUpdated }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (e EVSE) String() string {
	text := newClassText("EVSE")
	text.add("uid", e.uid)
	addOptional(text, "evse_id", e.evseId)
	text.add("status", e.status)
	text.addList("status_schedule", len(e.statusSchedule))
	text.addList("capabilities", len(e.capabilities))
	text.addList(connectorsField, len(e.connectors))
	addOptional(text, "floor_level", e.floorLevel)
	addOptional(text, "coordinates", e.coordinates)
	addOptional(text, "physical_reference", e.physicalReference)
	text.addList("directions", len(e.directions))
	text.addList("parking_restrictions", len(e.parkingRestrictions))
	text.addList("parking", len(e.parking))
	text.addList("images", len(e.images))
	text.addList("accepted_service_providers", len(e.acceptedServiceProviders))
	text.add("last_updated", e.lastUpdated)

	return text.String()
}
