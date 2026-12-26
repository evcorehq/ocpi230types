package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ConnectorFormat("")

// ConnectorFormat is the OCPI 2.3.0 enum ConnectorFormat: "The format of the
// connector, whether it is a socket or a plug."
//
// Spec: OCPI 2.3.0 Edition 2, Locations, ConnectorFormat enum.
type ConnectorFormat string

// The values of [ConnectorFormat], as OCPI 2.3.0 Edition 2 lists them in
// Locations, ConnectorFormat enum.
const (
	// ConnectorFormatSocket is "SOCKET": "The connector is a socket; the EV
	// user needs to bring a fitting plug."
	ConnectorFormatSocket ConnectorFormat = "SOCKET"
	// ConnectorFormatCable is "CABLE": "The connector is an attached cable;
	// the EV users car needs to have a fitting inlet."
	ConnectorFormatCable ConnectorFormat = "CABLE"
)

// IsValid reports whether the spec lists the value.
func (c ConnectorFormat) IsValid() bool {
	switch c {
	case ConnectorFormatSocket, ConnectorFormatCable:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ConnectorFormat) String() string { return string(c) }

// ParseConnectorFormat returns the [ConnectorFormat] whose value is exactly
// input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseConnectorFormat(input string) (ConnectorFormat, error) {
	return parseEnum[ConnectorFormat](
		input, "ConnectorFormat", "Locations, ConnectorFormat",
	)
}
