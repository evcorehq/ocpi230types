package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*InvoiceReconciliationRecord)(nil)

// InvoiceReconciliationRecordFields holds the fields of an
// [InvoiceReconciliationRecord]. Create each value with its own constructor.
type InvoiceReconciliationRecordFields struct {
	// CountryCode is country_code, CiString(2), required: "ISO-3166 alpha-2
	// country code of the party that 'owns' this record."
	CountryCode CiString2
	// PartyId is party_id, CiString(3), required: "ID of the party that
	// 'owns' this record."
	PartyId CiString3
	// Id is id, CiString(36), required: "Uniquely identifies an
	// InvoiceReconciliationRecord."
	Id CiString36
	// InvoiceId is invoice_id, CiString(255), required: "An identifier
	// identifying an invoice sent by the party issuing this Invoice
	// Reconciliation Record."
	InvoiceId CiString255
	// Cdrs is cdrs, items of type CiString(36), a list with at least one
	// item: "The unique identifiers of the CDRs that are invoiced by the
	// invoice identified by the value of the invoice_id field."
	Cdrs []CiString36
	// LastUpdated is last_updated, DateTime, required: "Timestamp at which
	// this Invoice Reconciliation Record was issued."
	LastUpdated DateTime
}

// InvoiceReconciliationRecord is the OCPI 2.3.0 class
// InvoiceReconciliationRecord: "Represents a record used for reconciling
// invoices, containing an identifier for the invoice and the associated CDRs."
//
// The id of a Credit CDR can have 39 characters, but the spec gives an item of
// cdrs at most 36.
//
// Spec: OCPI 2.3.0 Edition 2, Invoice Reconciliation,
// InvoiceReconciliationRecord class.
type InvoiceReconciliationRecord struct {
	countryCode CiString2
	partyId     CiString3
	id          CiString36
	invoiceId   CiString255
	cdrs        []CiString36
	lastUpdated DateTime
}

// NewInvoiceReconciliationRecord creates an [InvoiceReconciliationRecord].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Cdrs is empty.
func NewInvoiceReconciliationRecord(
	fields InvoiceReconciliationRecordFields,
) (InvoiceReconciliationRecord, error) {
	err := checkNotEmpty(
		"cdrs", identifierType,
		"Invoice Reconciliation, InvoiceReconciliationRecord",
		len(fields.Cdrs),
	)
	if err != nil {
		return InvoiceReconciliationRecord{}, err
	}

	return InvoiceReconciliationRecord{
		countryCode: fields.CountryCode,
		partyId:     fields.PartyId,
		id:          fields.Id,
		invoiceId:   fields.InvoiceId,
		cdrs:        copyList(fields.Cdrs),
		lastUpdated: fields.LastUpdated,
	}, nil
}

// CountryCode returns the field country_code.
func (i InvoiceReconciliationRecord) CountryCode() CiString2 {
	return i.countryCode
}

// PartyId returns the field party_id.
func (i InvoiceReconciliationRecord) PartyId() CiString3 { return i.partyId }

// Id returns the field id.
func (i InvoiceReconciliationRecord) Id() CiString36 { return i.id }

// InvoiceId returns the field invoice_id.
func (i InvoiceReconciliationRecord) InvoiceId() CiString255 {
	return i.invoiceId
}

// Cdrs returns a copy of the field cdrs.
func (i InvoiceReconciliationRecord) Cdrs() []CiString36 {
	return copyList(i.cdrs)
}

// LastUpdated returns the field last_updated.
func (i InvoiceReconciliationRecord) LastUpdated() DateTime {
	return i.lastUpdated
}

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (i InvoiceReconciliationRecord) String() string {
	text := newClassText("InvoiceReconciliationRecord")
	text.add("country_code", i.countryCode)
	text.add("party_id", i.partyId)
	text.add("id", i.id)
	text.add("invoice_id", i.invoiceId)
	text.addList("cdrs", len(i.cdrs))
	text.add("last_updated", i.lastUpdated)

	return text.String()
}
