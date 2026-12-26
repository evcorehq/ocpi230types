package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ConnectorCapability("")

// ConnectorCapability is the OCPI 2.3.0 OpenEnum ConnectorCapability:
// "Functionalities that a Connector may or may not support."
//
// The values tell a driver what works at the connector. "Mere support for a
// standard by the charging hardware is not enough to warrant the presence of
// these capabilities."
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, ConnectorCapability OpenEnum.
type ConnectorCapability string

// The values of [ConnectorCapability] that OCPI 2.3.0 Edition 2 lists in
// Locations, ConnectorCapability OpenEnum.
const (
	// ConnectorCapabilityISO151182PlugAndCharge is
	// "ISO_15118_2_PLUG_AND_CHARGE": "The Connector supports authentication
	// of the Driver using a contract certificate stored in the vehicle
	// according to ISO 15118-2."
	ConnectorCapabilityISO151182PlugAndCharge ConnectorCapability = "ISO_15118_2_PLUG_AND_CHARGE"
	// ConnectorCapabilityISO1511820PlugAndCharge is
	// "ISO_15118_20_PLUG_AND_CHARGE": "The Connector supports authentication
	// of the Driver using a contract certificate stored in the vehicle
	// according to ISO 15118-20."
	ConnectorCapabilityISO1511820PlugAndCharge ConnectorCapability = "ISO_15118_20_PLUG_AND_CHARGE"
)

// IsKnown reports whether the spec lists the value.
func (c ConnectorCapability) IsKnown() bool {
	switch c {
	case ConnectorCapabilityISO151182PlugAndCharge,
		ConnectorCapabilityISO1511820PlugAndCharge:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ConnectorCapability) String() string { return string(c) }

// ParseConnectorCapability returns the [ConnectorCapability] whose value is
// input. It accepts a value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseConnectorCapability(input string) (ConnectorCapability, error) {
	return parseOpenEnum[ConnectorCapability](
		input, "ConnectorCapability", "Locations, ConnectorCapability",
	)
}
