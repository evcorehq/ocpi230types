package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ClientInfo)(nil)

// ClientInfoFields holds the fields of a [ClientInfo]. Create each value with
// its own constructor.
type ClientInfoFields struct {
	// PartyId is party_id, CiString(3), required: "CPO or eMSP ID of this
	// party (following the 15118 ISO standard), as used in the credentials
	// exchange."
	PartyId CiString3
	// CountryCode is country_code, CiString(2), required: "Country code of
	// the country this party is operating in, as used in the credentials
	// exchange."
	CountryCode CiString2
	// Role is role, [Role], required: "The role of the connected party."
	Role Role
	// Status is status, [ConnectionStatus], required: "Status of the
	// connection to the party."
	Status ConnectionStatus
	// LastUpdated is last_updated, DateTime, required: "Timestamp when this
	// ClientInfo object was last updated."
	LastUpdated DateTime
}

// ClientInfo is the OCPI 2.3.0 class ClientInfo: the state of a party that is
// connected to a Hub.
//
// Spec: OCPI 2.3.0 Edition 2, Hub Client Info, ClientInfo class.
type ClientInfo struct {
	partyId     CiString3
	countryCode CiString2
	role        Role
	status      ConnectionStatus
	lastUpdated DateTime
}

// NewClientInfo creates a [ClientInfo].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Role or Status is empty.
//   - [ErrInvalidValue] if the spec does not list Role or Status.
func NewClientInfo(fields ClientInfoFields) (ClientInfo, error) {
	err := errors.Join(
		checkEnum("role", fields.Role, ParseRole),
		checkEnum("status", fields.Status, ParseConnectionStatus),
	)
	if err != nil {
		return ClientInfo{}, err
	}

	return ClientInfo{
		partyId:     fields.PartyId,
		countryCode: fields.CountryCode,
		role:        fields.Role,
		status:      fields.Status,
		lastUpdated: fields.LastUpdated,
	}, nil
}

// PartyId returns the field party_id.
func (c ClientInfo) PartyId() CiString3 { return c.partyId }

// CountryCode returns the field country_code.
func (c ClientInfo) CountryCode() CiString2 { return c.countryCode }

// Role returns the field role.
func (c ClientInfo) Role() Role { return c.role }

// Status returns the field status.
func (c ClientInfo) Status() ConnectionStatus { return c.status }

// LastUpdated returns the field last_updated.
func (c ClientInfo) LastUpdated() DateTime { return c.lastUpdated }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (c ClientInfo) String() string {
	text := newClassText("ClientInfo")
	text.add("party_id", c.partyId)
	text.add("country_code", c.countryCode)
	text.add("role", c.role)
	text.add("status", c.status)
	text.add("last_updated", c.lastUpdated)

	return text.String()
}
