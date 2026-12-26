package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*CdrToken)(nil)

// CdrTokenFields holds the fields of a [CdrToken]. Create each value with its
// own constructor.
type CdrTokenFields struct {
	// CountryCode is country_code, CiString(2), required: "ISO-3166 alpha-2
	// country code of the MSP that 'owns' this Token."
	CountryCode CiString2
	// PartyId is party_id, CiString(3), required: "ID of the eMSP that 'owns'
	// this Token (following the ISO-15118 standard)."
	PartyId CiString3
	// Uid is uid, CiString(36), required: "Unique ID by which this Token can
	// be identified."
	Uid CiString36
	// Type is type, [TokenType], required: "Type of the token".
	Type TokenType
	// ContractId is contract_id, CiString(36), required: "Uniquely identifies
	// the EV driver contract token within the eMSP's platform (and
	// suboperator platforms)."
	ContractId CiString36
}

// CdrToken is the OCPI 2.3.0 class CdrToken: the part of a Token that a
// Session and a CDR hold.
//
// Spec: OCPI 2.3.0 Edition 2, CDRs, CdrToken class.
type CdrToken struct {
	countryCode CiString2
	partyId     CiString3
	uid         CiString36
	kind        TokenType
	contractId  CiString36
}

// NewCdrToken creates a [CdrToken].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrInvalidValue] if Type is not text that [ParseTokenType] accepts.
func NewCdrToken(fields CdrTokenFields) (CdrToken, error) {
	err := checkEnum(typeField, fields.Type, ParseTokenType)
	if err != nil {
		return CdrToken{}, err
	}

	return CdrToken{
		countryCode: fields.CountryCode,
		partyId:     fields.PartyId,
		uid:         fields.Uid,
		kind:        fields.Type,
		contractId:  fields.ContractId,
	}, nil
}

// CountryCode returns the field country_code.
func (c CdrToken) CountryCode() CiString2 { return c.countryCode }

// PartyId returns the field party_id.
func (c CdrToken) PartyId() CiString3 { return c.partyId }

// Uid returns the field uid.
func (c CdrToken) Uid() CiString36 { return c.uid }

// Type returns the field type.
func (c CdrToken) Type() TokenType { return c.kind }

// ContractId returns the field contract_id.
func (c CdrToken) ContractId() CiString36 { return c.contractId }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (c CdrToken) String() string {
	text := newClassText("CdrToken")
	text.add("country_code", c.countryCode)
	text.add("party_id", c.partyId)
	text.add("uid", c.uid)
	text.add(typeField, c.kind)
	text.add("contract_id", c.contractId)

	return text.String()
}
