package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CdrLocation)(nil)

// CdrLocationFields holds the fields of a [CdrLocation]. Create each value
// with its own constructor. A nil pointer leaves an optional field out.
type CdrLocationFields struct {
	// Id is id, CiString(36), required: "Uniquely identifies the location
	// within the CPO's platform (and suboperator platforms). This field can
	// never be changed, modified or renamed."
	Id CiString36
	// Name is name, string(255), optional: "Display name of the location."
	Name *String255
	// Address is address, string(45), required: "Street/block name and house
	// number if available."
	Address String45
	// City is city, string(45), required: "City or town."
	City String45
	// PostalCode is postal_code, string(10), optional: "Postal code of the
	// location, may only be omitted when the location has no postal code: in
	// some countries charging locations at highways don't have postal codes."
	PostalCode *String10
	// State is state, string(20), optional: "State only to be used when
	// relevant."
	State *String20
	// Country is country, string(3), required: "ISO 3166-1 alpha-3 code for
	// the country of this location."
	Country String3
	// Coordinates is coordinates, [GeoLocation], required: "Coordinates of
	// the location."
	Coordinates GeoLocation
	// EvseUid is evse_uid, CiString(36), required: "Uniquely identifies the
	// EVSE within the CPO's platform (and suboperator platforms). Allowed to
	// be set to: #NA when this CDR is created for a reservation that never
	// resulted in a charging session."
	EvseUid CiString36
	// EvseId is evse_id, CiString(48), required: "Compliant with the
	// following specification for EVSE ID: "E-mobility ID-codes: the purpose
	// of IDs, ID usage and ID format"
	// (https://evroaming.org/contract-evse-ids/). Allowed to be set to: #NA
	// when this CDR is created for a reservation that never resulted in a
	// charging session."
	EvseId CiString48
	// ConnectorId is connector_id, CiString(36), required: "Identifier of the
	// connector within the EVSE. Allowed to be set to: #NA when this CDR is
	// created for a reservation that never resulted in a charging session."
	ConnectorId CiString36
	// ConnectorStandard is connector_standard, [ConnectorType], required:
	// "The standard of the installed connector."
	ConnectorStandard ConnectorType
	// ConnectorFormat is connector_format, [ConnectorFormat], required: "The
	// format (socket/cable) of the installed connector."
	ConnectorFormat ConnectorFormat
	// ConnectorPowerType is connector_power_type, [PowerType], required.
	ConnectorPowerType PowerType
}

// CdrLocation is the OCPI 2.3.0 class CdrLocation: "The CdrLocation class
// contains only the relevant information from the Location object that is
// needed in a CDR."
//
// When a CDR is for a reservation that never became a session, the three
// connector enums "can be set to any value and should be ignored by the
// Receiver". The constructor still needs a value that the spec lists.
//
// Do not compare two CdrLocation values with ==, because an optional field is
// a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, CdrLocation class.
type CdrLocation struct {
	id                 CiString36
	name               *String255
	address            String45
	city               String45
	postalCode         *String10
	state              *String20
	country            String3
	coordinates        GeoLocation
	evseUid            CiString36
	evseId             CiString48
	connectorId        CiString36
	connectorStandard  ConnectorType
	connectorFormat    ConnectorFormat
	connectorPowerType PowerType
}

// NewCdrLocation creates a [CdrLocation].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrInvalidValue] if ConnectorStandard is not text that
//     [ParseConnectorType] accepts.
//   - [ErrEmptyValue] or ErrInvalidValue if ConnectorFormat or
//     ConnectorPowerType is a value that the spec does not list.
func NewCdrLocation(fields CdrLocationFields) (CdrLocation, error) {
	err := errors.Join(
		checkEnum(
			"connector_standard", fields.ConnectorStandard, ParseConnectorType,
		),
		checkEnum(
			"connector_format", fields.ConnectorFormat, ParseConnectorFormat,
		),
		checkEnum(
			"connector_power_type", fields.ConnectorPowerType, ParsePowerType,
		),
	)
	if err != nil {
		return CdrLocation{}, err
	}

	return CdrLocation{
		id:                 fields.Id,
		name:               copyPointer(fields.Name),
		address:            fields.Address,
		city:               fields.City,
		postalCode:         copyPointer(fields.PostalCode),
		state:              copyPointer(fields.State),
		country:            fields.Country,
		coordinates:        fields.Coordinates,
		evseUid:            fields.EvseUid,
		evseId:             fields.EvseId,
		connectorId:        fields.ConnectorId,
		connectorStandard:  fields.ConnectorStandard,
		connectorFormat:    fields.ConnectorFormat,
		connectorPowerType: fields.ConnectorPowerType,
	}, nil
}

// Id returns the field id.
func (c CdrLocation) Id() CiString36 { return c.id }

// Name returns a copy of the field name, or nil if it is absent.
func (c CdrLocation) Name() *String255 { return copyPointer(c.name) }

// Address returns the field address.
func (c CdrLocation) Address() String45 { return c.address }

// City returns the field city.
func (c CdrLocation) City() String45 { return c.city }

// PostalCode returns a copy of the field postal_code, or nil if it is absent.
func (c CdrLocation) PostalCode() *String10 { return copyPointer(c.postalCode) }

// State returns a copy of the field state, or nil if it is absent.
func (c CdrLocation) State() *String20 { return copyPointer(c.state) }

// Country returns the field country.
func (c CdrLocation) Country() String3 { return c.country }

// Coordinates returns the field coordinates.
func (c CdrLocation) Coordinates() GeoLocation { return c.coordinates }

// EvseUid returns the field evse_uid.
func (c CdrLocation) EvseUid() CiString36 { return c.evseUid }

// EvseId returns the field evse_id.
func (c CdrLocation) EvseId() CiString48 { return c.evseId }

// ConnectorId returns the field connector_id.
func (c CdrLocation) ConnectorId() CiString36 { return c.connectorId }

// ConnectorStandard returns the field connector_standard.
func (c CdrLocation) ConnectorStandard() ConnectorType {
	return c.connectorStandard
}

// ConnectorFormat returns the field connector_format.
func (c CdrLocation) ConnectorFormat() ConnectorFormat {
	return c.connectorFormat
}

// ConnectorPowerType returns the field connector_power_type.
func (c CdrLocation) ConnectorPowerType() PowerType {
	return c.connectorPowerType
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (c CdrLocation) String() string {
	text := newClassText("CdrLocation")
	text.add("id", c.id)
	addOptional(text, "name", c.name)
	text.add("address", c.address)
	text.add("city", c.city)
	addOptional(text, "postal_code", c.postalCode)
	addOptional(text, "state", c.state)
	text.add("country", c.country)
	text.add("coordinates", c.coordinates)
	text.add("evse_uid", c.evseUid)
	text.add("evse_id", c.evseId)
	text.add("connector_id", c.connectorId)
	text.add("connector_standard", c.connectorStandard)
	text.add("connector_format", c.connectorFormat)
	text.add("connector_power_type", c.connectorPowerType)

	return text.String()
}
