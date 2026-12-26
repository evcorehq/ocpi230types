package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CDR)(nil)

// CDRFields holds the fields of a [CDR]. Create each value with its own
// constructor. A nil pointer leaves an optional field out.
type CDRFields struct {
	// CountryCode is country_code, CiString(2), required: "ISO-3166 alpha-2
	// country code of the CPO that 'owns' this CDR."
	CountryCode CiString2
	// PartyId is party_id, CiString(3), required: "ID of the CPO that 'owns'
	// this CDR (following the ISO-15118 standard)."
	PartyId CiString3
	// Id is id, CiString(39), required: "Uniquely identifies the CDR, the ID
	// SHALL be unique per country_code/party_id combination. Normal
	// (non-credit) CDRs SHALL only have an ID with a maximum length of 36."
	Id CiString39
	// StartDateTime is start_date_time, DateTime, required: "Start timestamp
	// of the charging session, or in-case of a reservation (before the start
	// of a session) the start of the reservation."
	StartDateTime DateTime
	// EndDateTime is end_date_time, DateTime, required: "The timestamp when
	// the session was completed/finished, charging might have finished before
	// the session ends, for example: EV is full, but parking cost also has to
	// be paid."
	EndDateTime DateTime
	// SessionId is session_id, CiString(36), optional: "Unique ID of the
	// Session for which this CDR is sent. Is only allowed to be omitted when
	// the CPO has not implemented the Sessions module or this CDR is the
	// result of a reservation that never became a charging session, thus no
	// OCPI Session."
	SessionId *CiString36
	// CdrToken is cdr_token, [CdrToken], required: "Token used to start this
	// charging session, including all the relevant information to identify
	// the unique token."
	CdrToken CdrToken
	// AuthMethod is auth_method, [AuthMethod], required: "Method used for
	// authentication. The last method SHALL be used in the CDR."
	AuthMethod AuthMethod
	// AuthorizationReference is authorization_reference, CiString(36),
	// optional: "Reference to the authorization given by the eMSP."
	AuthorizationReference *CiString36
	// CdrLocation is cdr_location, [CdrLocation], required: "Location where
	// the charging session took place, including only the relevant EVSE and
	// Connector."
	CdrLocation CdrLocation
	// MeterId is meter_id, string(255), optional: "Identification of the
	// Meter inside the Charge Point."
	MeterId *String255
	// Currency is currency, string(3), required: "Currency of the CDR in ISO
	// 4217 Code."
	Currency String3
	// Tariffs is tariffs, items of type [Tariff], a list that can be empty:
	// "List of relevant Tariffs, see: Tariff. When relevant, a _Free of
	// Charge_ tariff should also be in this list, and point to a defined
	// _Free of Charge_ Tariff."
	Tariffs []Tariff
	// ChargingPeriods is charging_periods, items of type [ChargingPeriod], a
	// list with at least one item: "List of Charging Periods that make up
	// this charging session."
	ChargingPeriods []ChargingPeriod
	// SignedData is signed_data, [SignedData], optional: "Signed data that
	// belongs to this charging Session."
	SignedData *SignedData
	// TotalCost is total_cost, [Price], required: "Total sum of all the costs
	// of this transaction in the specified currency."
	TotalCost Price
	// TotalFixedCost is total_fixed_cost, [Price], optional: "Total sum of
	// all the fixed costs in the specified currency, except fixed price
	// components of parking and reservation. The cost not depending on amount
	// of time/energy used etc."
	TotalFixedCost *Price
	// TotalEnergy is total_energy, number, required: "Total energy charged,
	// in kWh."
	TotalEnergy Number
	// TotalEnergyCost is total_energy_cost, [Price], optional: "Total sum of
	// all the cost of all the energy used, in the specified currency."
	TotalEnergyCost *Price
	// TotalTime is total_time, number, required: "Total duration of the
	// charging session (including the duration of charging and not charging),
	// in hours."
	TotalTime Number
	// TotalTimeCost is total_time_cost, [Price], optional: "Total sum of all
	// the cost related to duration of charging during this transaction, in
	// the specified currency."
	TotalTimeCost *Price
	// TotalParkingTime is total_parking_time, number, optional: "Total
	// duration of the charging session where the EV was not charging (no
	// energy was transferred between EVSE and EV), in hours."
	TotalParkingTime *Number
	// TotalParkingCost is total_parking_cost, [Price], optional: "Total sum
	// of all the cost related to parking of this transaction, including fixed
	// price components, in the specified currency."
	TotalParkingCost *Price
	// TotalReservationCost is total_reservation_cost, [Price], optional:
	// "Total sum of all the cost related to a reservation of a Charge Point,
	// including fixed price components, in the specified currency."
	TotalReservationCost *Price
	// Remark is remark, string(255), optional: "Optional remark, can be used
	// to provide additional human readable information to the CDR, for
	// example: reason why a transaction was stopped."
	Remark *String255
	// InvoiceReferenceId is invoice_reference_id, CiString(39), optional:
	// "This field can be used to reference an invoice, that will later be
	// send for this CDR. Making it easier to link a CDR to a given invoice.
	// Maybe even group CDRs that will be on the same invoice."
	InvoiceReferenceId *CiString39
	// Credit is credit, boolean, optional: "When set to true, this is a
	// Credit CDR, and the field credit_reference_id needs to be set as well."
	Credit *bool
	// CreditReferenceId is credit_reference_id, CiString(39), optional: "Is
	// required to be set for a Credit CDR. This SHALL contain the id of the
	// CDR for which this is a Credit CDR."
	CreditReferenceId *CiString39
	// HomeChargingCompensation is home_charging_compensation, boolean,
	// optional: "When set to true, this CDR is for a charging session using
	// the home charger of the EV Driver for which the energy cost needs to be
	// financial compensated to the EV Driver."
	HomeChargingCompensation *bool
	// LastUpdated is last_updated, DateTime, required: "Timestamp when this
	// CDR was last updated (or created)."
	LastUpdated DateTime
}

// CDR is the OCPI 2.3.0 class CDR: "The CDR object describes the charging
// session and its costs, how these costs are composed, etc."
//
// The constructor does not calculate costs, so it does not compare the totals
// with the periods.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, CDR class.
type CDR struct {
	countryCode              CiString2
	partyId                  CiString3
	id                       CiString39
	startDateTime            DateTime
	endDateTime              DateTime
	sessionId                *CiString36
	cdrToken                 CdrToken
	authMethod               AuthMethod
	authorizationReference   *CiString36
	cdrLocation              CdrLocation
	meterId                  *String255
	currency                 String3
	tariffs                  []Tariff
	chargingPeriods          []ChargingPeriod
	signedData               *SignedData
	totalCost                Price
	totalFixedCost           *Price
	totalEnergy              Number
	totalEnergyCost          *Price
	totalTime                Number
	totalTimeCost            *Price
	totalParkingTime         *Number
	totalParkingCost         *Price
	totalReservationCost     *Price
	remark                   *String255
	invoiceReferenceId       *CiString39
	credit                   *bool
	creditReferenceId        *CiString39
	homeChargingCompensation *bool
	lastUpdated              DateTime
}

// NewCDR creates a [CDR].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if AuthMethod or ChargingPeriods is empty.
//   - [ErrInvalidValue] if the spec does not list AuthMethod.
//   - ErrInvalidValue if a dimension in ChargingPeriods has a type that is
//     only for Sessions.
//   - ErrEmptyValue if Credit is true and CreditReferenceId is nil.
//   - ErrInvalidValue if Credit is not true and Id has more than 36
//     characters.
func NewCDR(fields CDRFields) (CDR, error) {
	err := errors.Join(
		checkCDRId(&fields),
		checkEnum("auth_method", fields.AuthMethod, ParseAuthMethod),
		checkNotEmpty(
			chargingPeriodsField, "ChargingPeriod", cdrSection,
			len(fields.ChargingPeriods),
		),
		checkCDRPeriods(fields.ChargingPeriods),
		checkCredit(&fields),
	)
	if err != nil {
		return CDR{}, err
	}

	return CDR{
		countryCode:              fields.CountryCode,
		partyId:                  fields.PartyId,
		id:                       fields.Id,
		startDateTime:            fields.StartDateTime,
		endDateTime:              fields.EndDateTime,
		sessionId:                copyPointer(fields.SessionId),
		cdrToken:                 fields.CdrToken,
		authMethod:               fields.AuthMethod,
		authorizationReference:   copyPointer(fields.AuthorizationReference),
		cdrLocation:              fields.CdrLocation,
		meterId:                  copyPointer(fields.MeterId),
		currency:                 fields.Currency,
		tariffs:                  copyList(fields.Tariffs),
		chargingPeriods:          copyList(fields.ChargingPeriods),
		signedData:               copyPointer(fields.SignedData),
		totalCost:                fields.TotalCost,
		totalFixedCost:           copyPointer(fields.TotalFixedCost),
		totalEnergy:              fields.TotalEnergy,
		totalEnergyCost:          copyPointer(fields.TotalEnergyCost),
		totalTime:                fields.TotalTime,
		totalTimeCost:            copyPointer(fields.TotalTimeCost),
		totalParkingTime:         copyPointer(fields.TotalParkingTime),
		totalParkingCost:         copyPointer(fields.TotalParkingCost),
		totalReservationCost:     copyPointer(fields.TotalReservationCost),
		remark:                   copyPointer(fields.Remark),
		invoiceReferenceId:       copyPointer(fields.InvoiceReferenceId),
		credit:                   copyPointer(fields.Credit),
		creditReferenceId:        copyPointer(fields.CreditReferenceId),
		homeChargingCompensation: copyPointer(fields.HomeChargingCompensation),
		lastUpdated:              fields.LastUpdated,
	}, nil
}

const (
	// chargingPeriodsField is the spec name of the field with the periods.
	chargingPeriodsField = "charging_periods"
	// cdrSection is the section that defines [CDR].
	cdrSection = "CDRs, CDR"
)

// CountryCode returns the field country_code.
func (c CDR) CountryCode() CiString2 { return c.countryCode }

// PartyId returns the field party_id.
func (c CDR) PartyId() CiString3 { return c.partyId }

// Id returns the field id.
func (c CDR) Id() CiString39 { return c.id }

// StartDateTime returns the field start_date_time.
func (c CDR) StartDateTime() DateTime { return c.startDateTime }

// EndDateTime returns the field end_date_time.
func (c CDR) EndDateTime() DateTime { return c.endDateTime }

// SessionId returns a copy of the field session_id, or nil if it is absent.
func (c CDR) SessionId() *CiString36 { return copyPointer(c.sessionId) }

// CdrToken returns the field cdr_token.
func (c CDR) CdrToken() CdrToken { return c.cdrToken }

// AuthMethod returns the field auth_method.
func (c CDR) AuthMethod() AuthMethod { return c.authMethod }

// AuthorizationReference returns a copy of the field authorization_reference,
// or nil if it is absent.
func (c CDR) AuthorizationReference() *CiString36 {
	return copyPointer(c.authorizationReference)
}

// CdrLocation returns the field cdr_location.
func (c CDR) CdrLocation() CdrLocation { return c.cdrLocation }

// MeterId returns a copy of the field meter_id, or nil if it is absent.
func (c CDR) MeterId() *String255 { return copyPointer(c.meterId) }

// Currency returns the field currency.
func (c CDR) Currency() String3 { return c.currency }

// Tariffs returns a copy of the field tariffs, or nil if the list is empty.
func (c CDR) Tariffs() []Tariff { return copyList(c.tariffs) }

// ChargingPeriods returns a copy of the field charging_periods.
func (c CDR) ChargingPeriods() []ChargingPeriod {
	return copyList(c.chargingPeriods)
}

// SignedData returns a copy of the field signed_data, or nil if it is absent.
func (c CDR) SignedData() *SignedData { return copyPointer(c.signedData) }

// TotalCost returns the field total_cost.
func (c CDR) TotalCost() Price { return c.totalCost }

// TotalFixedCost returns a copy of the field total_fixed_cost, or nil if it is
// absent.
func (c CDR) TotalFixedCost() *Price { return copyPointer(c.totalFixedCost) }

// TotalEnergy returns the field total_energy.
func (c CDR) TotalEnergy() Number { return c.totalEnergy }

// TotalEnergyCost returns a copy of the field total_energy_cost, or nil if it
// is absent.
func (c CDR) TotalEnergyCost() *Price { return copyPointer(c.totalEnergyCost) }

// TotalTime returns the field total_time.
func (c CDR) TotalTime() Number { return c.totalTime }

// TotalTimeCost returns a copy of the field total_time_cost, or nil if it is
// absent.
func (c CDR) TotalTimeCost() *Price { return copyPointer(c.totalTimeCost) }

// TotalParkingTime returns a copy of the field total_parking_time, or nil if
// it is absent.
func (c CDR) TotalParkingTime() *Number {
	return copyPointer(c.totalParkingTime)
}

// TotalParkingCost returns a copy of the field total_parking_cost, or nil if
// it is absent.
func (c CDR) TotalParkingCost() *Price {
	return copyPointer(c.totalParkingCost)
}

// TotalReservationCost returns a copy of the field total_reservation_cost, or
// nil if it is absent.
func (c CDR) TotalReservationCost() *Price {
	return copyPointer(c.totalReservationCost)
}

// Remark returns a copy of the field remark, or nil if it is absent.
func (c CDR) Remark() *String255 { return copyPointer(c.remark) }

// InvoiceReferenceId returns a copy of the field invoice_reference_id, or nil
// if it is absent.
func (c CDR) InvoiceReferenceId() *CiString39 {
	return copyPointer(c.invoiceReferenceId)
}

// Credit returns a copy of the field credit, or nil if it is absent.
func (c CDR) Credit() *bool { return copyPointer(c.credit) }

// CreditReferenceId returns a copy of the field credit_reference_id, or nil if
// it is absent.
func (c CDR) CreditReferenceId() *CiString39 {
	return copyPointer(c.creditReferenceId)
}

// HomeChargingCompensation returns a copy of the field
// home_charging_compensation, or nil if it is absent.
func (c CDR) HomeChargingCompensation() *bool {
	return copyPointer(c.homeChargingCompensation)
}

// LastUpdated returns the field last_updated.
func (c CDR) LastUpdated() DateTime { return c.lastUpdated }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (c CDR) String() string {
	text := newClassText("CDR")
	text.add("country_code", c.countryCode)
	text.add("party_id", c.partyId)
	text.add("id", c.id)
	text.add("start_date_time", c.startDateTime)
	text.add("end_date_time", c.endDateTime)
	addOptional(text, "session_id", c.sessionId)
	text.add("cdr_token", c.cdrToken)
	text.add("auth_method", c.authMethod)
	addOptional(text, "authorization_reference", c.authorizationReference)
	text.add("cdr_location", c.cdrLocation)
	addOptional(text, "meter_id", c.meterId)
	text.add("currency", c.currency)
	text.addList("tariffs", len(c.tariffs))
	text.addList(chargingPeriodsField, len(c.chargingPeriods))
	addOptional(text, "signed_data", c.signedData)
	text.add("total_cost", c.totalCost)
	addOptional(text, "total_fixed_cost", c.totalFixedCost)
	text.add("total_energy", c.totalEnergy)
	addOptional(text, "total_energy_cost", c.totalEnergyCost)
	text.add("total_time", c.totalTime)
	addOptional(text, "total_time_cost", c.totalTimeCost)
	addOptional(text, "total_parking_time", c.totalParkingTime)
	addOptional(text, "total_parking_cost", c.totalParkingCost)
	addOptional(text, "total_reservation_cost", c.totalReservationCost)
	addOptional(text, "remark", c.remark)
	addOptional(text, "invoice_reference_id", c.invoiceReferenceId)
	text.addOptionalBool("credit", c.credit)
	addOptional(text, "credit_reference_id", c.creditReferenceId)
	text.addOptionalBool(
		"home_charging_compensation", c.homeChargingCompensation,
	)
	text.add("last_updated", c.lastUpdated)

	return text.String()
}
