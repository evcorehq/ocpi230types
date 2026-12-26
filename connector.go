package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Connector)(nil)

// ConnectorFields holds the fields of a [Connector]. Create each value with
// its own constructor. A nil pointer leaves an optional field out.
type ConnectorFields struct {
	// Id is id, CiString(36), required: "Identifier of the Connector within
	// the EVSE."
	Id CiString36
	// Standard is standard, [ConnectorType], required: "The standard of the
	// installed connector."
	Standard ConnectorType
	// Format is format, [ConnectorFormat], required: "The format
	// (socket/cable) of the installed connector."
	Format ConnectorFormat
	// PowerType is power_type, [PowerType], required.
	PowerType PowerType
	// MaxVoltage is max_voltage, int, required: "Maximum voltage of the
	// connector (line to neutral for AC_3_PHASE), in volt [V]. For example:
	// DC Chargers might vary the voltage during charging when battery almost
	// full."
	MaxVoltage int
	// MaxAmperage is max_amperage, int, required: "Maximum amperage of the
	// connector, in ampere [A]."
	MaxAmperage int
	// MaxElectricPower is max_electric_power, int, optional: "Maximum
	// electric power that can be delivered by this connector, in Watts (W).
	// When the maximum electric power is lower than the calculated value from
	// voltage and amperage, this value should be set."
	MaxElectricPower *int
	// TariffIds is tariff_ids, items of type CiString(36), a list that can be
	// empty: "Identifiers of the currently valid charging tariffs. Multiple
	// tariffs are possible, but only one of each Tariff.type can be active at
	// the same time." The constructor cannot check this, because it does not
	// see the tariffs.
	TariffIds []CiString36
	// TermsAndConditions is terms_and_conditions, URL, optional: "URL to the
	// operator's terms and conditions."
	TermsAndConditions *URL
	// Capabilities is capabilities, items of type [ConnectorCapability], a
	// list that can be empty: "A list of functionalities that the connector
	// is capable of."
	Capabilities []ConnectorCapability
	// LastUpdated is last_updated, DateTime, required: "Timestamp when this
	// Connector was last updated (or created)."
	LastUpdated DateTime
}

// Connector is the OCPI 2.3.0 class Connector: "A Connector is the socket or
// cable and plug available for the EV to use."
//
// "A Connector always belongs to an EVSE object."
//
// The spec states no range for the numbers, so the constructor accepts any.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Connector class.
type Connector struct {
	id                 CiString36
	standard           ConnectorType
	format             ConnectorFormat
	powerType          PowerType
	maxVoltage         int
	maxAmperage        int
	maxElectricPower   *int
	tariffIds          []CiString36
	termsAndConditions *URL
	capabilities       []ConnectorCapability
	lastUpdated        DateTime
}

// NewConnector creates a [Connector].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Format or PowerType is empty.
//   - [ErrInvalidValue] if the spec does not list Format or PowerType.
//   - ErrInvalidValue if Standard is not text that [ParseConnectorType]
//     accepts, or an item of Capabilities is not text that
//     [ParseConnectorCapability] accepts.
func NewConnector(fields ConnectorFields) (Connector, error) {
	err := errors.Join(
		checkEnum("standard", fields.Standard, ParseConnectorType),
		checkEnum("format", fields.Format, ParseConnectorFormat),
		checkEnum("power_type", fields.PowerType, ParsePowerType),
		checkEnums(
			"capabilities", fields.Capabilities, ParseConnectorCapability,
		),
	)
	if err != nil {
		return Connector{}, err
	}

	return Connector{
		id:                 fields.Id,
		standard:           fields.Standard,
		format:             fields.Format,
		powerType:          fields.PowerType,
		maxVoltage:         fields.MaxVoltage,
		maxAmperage:        fields.MaxAmperage,
		maxElectricPower:   copyPointer(fields.MaxElectricPower),
		tariffIds:          copyList(fields.TariffIds),
		termsAndConditions: copyPointer(fields.TermsAndConditions),
		capabilities:       copyList(fields.Capabilities),
		lastUpdated:        fields.LastUpdated,
	}, nil
}

// Id returns the field id.
func (c Connector) Id() CiString36 { return c.id }

// Standard returns the field standard.
func (c Connector) Standard() ConnectorType { return c.standard }

// Format returns the field format.
func (c Connector) Format() ConnectorFormat { return c.format }

// PowerType returns the field power_type.
func (c Connector) PowerType() PowerType { return c.powerType }

// MaxVoltage returns the field max_voltage.
func (c Connector) MaxVoltage() int { return c.maxVoltage }

// MaxAmperage returns the field max_amperage.
func (c Connector) MaxAmperage() int { return c.maxAmperage }

// MaxElectricPower returns a copy of the field max_electric_power, or nil if
// it is absent.
func (c Connector) MaxElectricPower() *int {
	return copyPointer(c.maxElectricPower)
}

// TariffIds returns a copy of the field tariff_ids, or nil if the list is
// empty.
func (c Connector) TariffIds() []CiString36 { return copyList(c.tariffIds) }

// TermsAndConditions returns a copy of the field terms_and_conditions, or nil
// if it is absent.
func (c Connector) TermsAndConditions() *URL {
	return copyPointer(c.termsAndConditions)
}

// Capabilities returns a copy of the field capabilities, or nil if the list is
// empty.
func (c Connector) Capabilities() []ConnectorCapability {
	return copyList(c.capabilities)
}

// LastUpdated returns the field last_updated.
func (c Connector) LastUpdated() DateTime { return c.lastUpdated }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (c Connector) String() string {
	text := newClassText("Connector")
	text.add("id", c.id)
	text.add("standard", c.standard)
	text.add("format", c.format)
	text.add("power_type", c.powerType)
	text.addInt("max_voltage", c.maxVoltage)
	text.addInt("max_amperage", c.maxAmperage)
	text.addOptionalInt("max_electric_power", c.maxElectricPower)
	text.addList("tariff_ids", len(c.tariffIds))
	addOptional(text, "terms_and_conditions", c.termsAndConditions)
	text.addList("capabilities", len(c.capabilities))
	text.add("last_updated", c.lastUpdated)

	return text.String()
}
