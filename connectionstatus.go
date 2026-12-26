package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ConnectionStatus("")

// ConnectionStatus is the OCPI 2.3.0 enum ConnectionStatus: the state of the
// connection between a Hub and a party.
//
// Spec: OCPI 2.3.0 Edition 2, Hub Client Info, ConnectionStatus enum.
type ConnectionStatus string

// The values of [ConnectionStatus], as OCPI 2.3.0 Edition 2 lists them in Hub
// Client Info, ConnectionStatus enum.
const (
	// ConnectionStatusConnected is "CONNECTED": "Party is connected."
	ConnectionStatusConnected ConnectionStatus = "CONNECTED"
	// ConnectionStatusOffline is "OFFLINE": "Party is currently not
	// connected."
	ConnectionStatusOffline ConnectionStatus = "OFFLINE"
	// ConnectionStatusPlanned is "PLANNED": "Connection to this party is
	// planned, but has never been connected."
	ConnectionStatusPlanned ConnectionStatus = "PLANNED"
	// ConnectionStatusSuspended is "SUSPENDED": "Party is now longer active,
	// will never connect anymore."
	ConnectionStatusSuspended ConnectionStatus = "SUSPENDED"
)

// IsValid reports whether the spec lists the value.
func (c ConnectionStatus) IsValid() bool {
	switch c {
	case ConnectionStatusConnected, ConnectionStatusOffline,
		ConnectionStatusPlanned, ConnectionStatusSuspended:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ConnectionStatus) String() string { return string(c) }

// ParseConnectionStatus returns the [ConnectionStatus] whose value is exactly
// input. The match is case-sensitive.
//
// It returns a [*ValidationError] that wraps [ErrEmptyValue] if input is
// empty, and [ErrInvalidValue] if the spec does not list input.
func ParseConnectionStatus(input string) (ConnectionStatus, error) {
	return parseEnum[ConnectionStatus](
		input, "ConnectionStatus", "Hub Client Info, ConnectionStatus",
	)
}
