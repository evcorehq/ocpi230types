package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Session)(nil)

// SessionFields holds the fields of a [Session]. Create each value with its
// own constructor. A nil pointer leaves an optional field out.
type SessionFields struct {
	// CountryCode is country_code, CiString(2), required: "ISO-3166 alpha-2
	// country code of the CPO that 'owns' this Session."
	CountryCode CiString2
	// PartyId is party_id, CiString(3), required: "ID of the CPO that 'owns'
	// this Session (following the ISO-15118 standard)."
	PartyId CiString3
	// Id is id, CiString(36), required: "The unique id that identifies the
	// charging session in the CPO platform."
	Id CiString36
	// StartDateTime is start_date_time, DateTime, required: "The timestamp
	// when the session became ACTIVE in the Charge Point. When the session is
	// still PENDING, this field SHALL be set to the time the Session was
	// created at the Charge Point."
	StartDateTime DateTime
	// EndDateTime is end_date_time, DateTime, optional: "The timestamp when
	// the session was completed/finished, charging might have finished before
	// the session ends, for example: EV is full, but parking cost also has to
	// be paid."
	EndDateTime *DateTime
	// Kwh is kwh, number, required: "How many kWh were charged."
	Kwh Number
	// CdrToken is cdr_token, [CdrToken], required: "Token used to start this
	// charging session, including all the relevant information to identify
	// the unique token."
	CdrToken CdrToken
	// AuthMethod is auth_method, [AuthMethod], required: "Method used for
	// authentication. This might change during a session."
	AuthMethod AuthMethod
	// AuthorizationReference is authorization_reference, CiString(36),
	// optional: "Reference to the authorization given by the eMSP."
	AuthorizationReference *CiString36
	// LocationId is location_id, CiString(36), required: "Location.id of the
	// Location object of this CPO, on which the charging session is/was
	// happening."
	LocationId CiString36
	// EvseUid is evse_uid, CiString(36), required: "EVSE.uid of the EVSE of
	// this Location on which the charging session is/was happening. Allowed
	// to be set to: #NA when this session is created for a reservation, but
	// no EVSE yet assigned to the driver."
	EvseUid CiString36
	// ConnectorId is connector_id, CiString(36), required: "Connector.id of
	// the Connector of this Location where the charging session is/was
	// happening. Allowed to be set to: #NA when this session is created for a
	// reservation, but no connector yet assigned to the driver."
	ConnectorId CiString36
	// MeterId is meter_id, string(255), optional: "Optional identification of
	// the kWh meter."
	MeterId *String255
	// Currency is currency, string(3), required: "ISO 4217 code of the
	// currency used for this session."
	Currency String3
	// ChargingPeriods is charging_periods, items of type [ChargingPeriod], a
	// list that can be empty: "An optional list of Charging Periods that can
	// be used to calculate and verify the total cost."
	ChargingPeriods []ChargingPeriod
	// TotalCost is total_cost, [Price], optional: "The total cost of the
	// session in the specified currency. This is the price that the eMSP will
	// have to pay to the CPO. A total_cost of 0.00 means free of charge. When
	// omitted, i.e. no price information is given in the Session object, it
	// does not imply the session is/was free of charge."
	TotalCost *Price
	// Status is status, [SessionStatus], required: "The status of the
	// session."
	Status SessionStatus
	// LastUpdated is last_updated, DateTime, required: "Timestamp when this
	// Session was last updated (or created)."
	LastUpdated DateTime
}

// Session is the OCPI 2.3.0 class Session: "The Session object describes one
// charging session."
//
// Spec: OCPI 2.3.0 Edition 2, Sessions, Session class.
type Session struct {
	countryCode            CiString2
	partyId                CiString3
	id                     CiString36
	startDateTime          DateTime
	endDateTime            *DateTime
	kwh                    Number
	cdrToken               CdrToken
	authMethod             AuthMethod
	authorizationReference *CiString36
	locationId             CiString36
	evseUid                CiString36
	connectorId            CiString36
	meterId                *String255
	currency               String3
	chargingPeriods        []ChargingPeriod
	totalCost              *Price
	status                 SessionStatus
	lastUpdated            DateTime
}

// NewSession creates a [Session].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if AuthMethod or Status is empty.
//   - [ErrInvalidValue] if the spec does not list AuthMethod or Status.
func NewSession(fields SessionFields) (Session, error) {
	err := errors.Join(
		checkEnum("auth_method", fields.AuthMethod, ParseAuthMethod),
		checkEnum("status", fields.Status, ParseSessionStatus),
	)
	if err != nil {
		return Session{}, err
	}

	return Session{
		countryCode:            fields.CountryCode,
		partyId:                fields.PartyId,
		id:                     fields.Id,
		startDateTime:          fields.StartDateTime,
		endDateTime:            copyPointer(fields.EndDateTime),
		kwh:                    fields.Kwh,
		cdrToken:               fields.CdrToken,
		authMethod:             fields.AuthMethod,
		authorizationReference: copyPointer(fields.AuthorizationReference),
		locationId:             fields.LocationId,
		evseUid:                fields.EvseUid,
		connectorId:            fields.ConnectorId,
		meterId:                copyPointer(fields.MeterId),
		currency:               fields.Currency,
		chargingPeriods:        copyList(fields.ChargingPeriods),
		totalCost:              copyPointer(fields.TotalCost),
		status:                 fields.Status,
		lastUpdated:            fields.LastUpdated,
	}, nil
}

// CountryCode returns the field country_code.
func (s Session) CountryCode() CiString2 { return s.countryCode }

// PartyId returns the field party_id.
func (s Session) PartyId() CiString3 { return s.partyId }

// Id returns the field id.
func (s Session) Id() CiString36 { return s.id }

// StartDateTime returns the field start_date_time.
func (s Session) StartDateTime() DateTime { return s.startDateTime }

// EndDateTime returns a copy of the field end_date_time, or nil if it is
// absent.
func (s Session) EndDateTime() *DateTime { return copyPointer(s.endDateTime) }

// Kwh returns the field kwh.
func (s Session) Kwh() Number { return s.kwh }

// CdrToken returns the field cdr_token.
func (s Session) CdrToken() CdrToken { return s.cdrToken }

// AuthMethod returns the field auth_method.
func (s Session) AuthMethod() AuthMethod { return s.authMethod }

// AuthorizationReference returns a copy of the field authorization_reference,
// or nil if it is absent.
func (s Session) AuthorizationReference() *CiString36 {
	return copyPointer(s.authorizationReference)
}

// LocationId returns the field location_id.
func (s Session) LocationId() CiString36 { return s.locationId }

// EvseUid returns the field evse_uid.
func (s Session) EvseUid() CiString36 { return s.evseUid }

// ConnectorId returns the field connector_id.
func (s Session) ConnectorId() CiString36 { return s.connectorId }

// MeterId returns a copy of the field meter_id, or nil if it is absent.
func (s Session) MeterId() *String255 { return copyPointer(s.meterId) }

// Currency returns the field currency.
func (s Session) Currency() String3 { return s.currency }

// ChargingPeriods returns a copy of the field charging_periods, or nil if the
// list is empty.
func (s Session) ChargingPeriods() []ChargingPeriod {
	return copyList(s.chargingPeriods)
}

// TotalCost returns a copy of the field total_cost, or nil if it is absent.
func (s Session) TotalCost() *Price { return copyPointer(s.totalCost) }

// Status returns the field status.
func (s Session) Status() SessionStatus { return s.status }

// LastUpdated returns the field last_updated.
func (s Session) LastUpdated() DateTime { return s.lastUpdated }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (s Session) String() string {
	text := newClassText("Session")
	text.add("country_code", s.countryCode)
	text.add("party_id", s.partyId)
	text.add("id", s.id)
	text.add("start_date_time", s.startDateTime)
	addOptional(text, "end_date_time", s.endDateTime)
	text.add("kwh", s.kwh)
	text.add("cdr_token", s.cdrToken)
	text.add("auth_method", s.authMethod)
	addOptional(text, "authorization_reference", s.authorizationReference)
	text.add("location_id", s.locationId)
	text.add("evse_uid", s.evseUid)
	text.add("connector_id", s.connectorId)
	addOptional(text, "meter_id", s.meterId)
	text.add("currency", s.currency)
	text.addList("charging_periods", len(s.chargingPeriods))
	addOptional(text, "total_cost", s.totalCost)
	text.add("status", s.status)
	text.add("last_updated", s.lastUpdated)

	return text.String()
}
