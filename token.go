package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Token)(nil)

// TokenFields holds the fields of a [Token]. Create each value with its own
// constructor. A nil pointer leaves an optional field out.
type TokenFields struct {
	// CountryCode is country_code, CiString(2), required: "ISO-3166 alpha-2
	// country code of the MSP that 'owns' this Token."
	CountryCode CiString2
	// PartyId is party_id, CiString(3), required: "ID of the eMSP that 'owns'
	// this Token (following the ISO-15118 standard)."
	PartyId CiString3
	// Uid is uid, CiString(36), required: "Unique ID by which this Token,
	// combined with the Token type, can be identified."
	Uid CiString36
	// Type is type, [TokenType], required: "Type of the token".
	Type TokenType
	// ContractId is contract_id, CiString(36), required: "Uniquely identifies
	// the EV Driver contract token within the eMSP's platform (and
	// suboperator platforms)."
	ContractId CiString36
	// VisualNumber is visual_number, string(64), optional: "Visual readable
	// number/identification as printed on the Token (RFID card), might be
	// equal to the contract_id."
	VisualNumber *String64
	// Issuer is issuer, string(64), required: "Issuing company, most of the
	// times the name of the company printed on the token (RFID card), not
	// necessarily the eMSP."
	Issuer String64
	// GroupId is group_id, CiString(36), optional: "This ID groups a couple
	// of tokens. This can be used to make two or more tokens work as one, so
	// that a session can be started with one token and stopped with another,
	// handy when a card and key-fob are given to the EV-driver." OCPP 1.5 and
	// 1.6 only support 20 characters.
	GroupId *CiString36
	// Valid is valid, boolean, required: "Is this Token valid".
	Valid bool
	// Whitelist is whitelist, [WhitelistType], required: "Indicates what type
	// of white-listing is allowed."
	Whitelist WhitelistType
	// Language is language, string(2), optional: "Language Code ISO 639-1.
	// This optional field indicates the Token owner's preferred interface
	// language. If the language is not provided or not supported then the CPO
	// is free to choose its own language."
	Language *String2
	// DefaultProfileType is default_profile_type, [ProfileType], optional:
	// "The default Charging Preference."
	DefaultProfileType *ProfileType
	// EnergyContract is energy_contract, [EnergyContract], optional: "When
	// the Charge Point supports using your own energy supplier/contract at a
	// Charge Point, information about the energy supplier/contract is needed
	// so the CPO knows which energy supplier to use."
	EnergyContract *EnergyContract
	// LastUpdated is last_updated, DateTime, required: "Timestamp when this
	// Token was last updated (or created)."
	LastUpdated DateTime
}

// Token is the OCPI 2.3.0 class Token: a means of a driver to start a session,
// such as an RFID card or the user of an app.
//
// "The combination of uid and type should be unique for every token within the
// eMSP's system."
//
// Do not compare two Token values with ==, because an optional field is a
// pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Tokens, Token class.
type Token struct {
	countryCode        CiString2
	partyId            CiString3
	uid                CiString36
	kind               TokenType
	contractId         CiString36
	visualNumber       *String64
	issuer             String64
	groupId            *CiString36
	valid              bool
	whitelist          WhitelistType
	language           *String2
	defaultProfileType *ProfileType
	energyContract     *EnergyContract
	lastUpdated        DateTime
}

// NewToken creates a [Token].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrInvalidValue] if Type is not text that [ParseTokenType] accepts.
//   - [ErrEmptyValue] if Whitelist is empty.
//   - ErrEmptyValue or ErrInvalidValue if Whitelist, or DefaultProfileType if
//     it is set, is a value that the spec does not list.
func NewToken(fields TokenFields) (Token, error) {
	err := errors.Join(
		checkEnum(tokenTypeField, fields.Type, ParseTokenType),
		checkEnum("whitelist", fields.Whitelist, ParseWhitelistType),
		checkOptionalEnum(
			"default_profile_type", fields.DefaultProfileType, ParseProfileType,
		),
	)
	if err != nil {
		return Token{}, err
	}

	return Token{
		countryCode:        fields.CountryCode,
		partyId:            fields.PartyId,
		uid:                fields.Uid,
		kind:               fields.Type,
		contractId:         fields.ContractId,
		visualNumber:       copyPointer(fields.VisualNumber),
		issuer:             fields.Issuer,
		groupId:            copyPointer(fields.GroupId),
		valid:              fields.Valid,
		whitelist:          fields.Whitelist,
		language:           copyPointer(fields.Language),
		defaultProfileType: copyPointer(fields.DefaultProfileType),
		energyContract:     copyPointer(fields.EnergyContract),
		lastUpdated:        fields.LastUpdated,
	}, nil
}

// CountryCode returns the field country_code.
func (t Token) CountryCode() CiString2 { return t.countryCode }

// PartyId returns the field party_id.
func (t Token) PartyId() CiString3 { return t.partyId }

// Uid returns the field uid.
func (t Token) Uid() CiString36 { return t.uid }

// Type returns the field type.
func (t Token) Type() TokenType { return t.kind }

// ContractId returns the field contract_id.
func (t Token) ContractId() CiString36 { return t.contractId }

// VisualNumber returns a copy of the field visual_number, or nil if it is
// absent.
func (t Token) VisualNumber() *String64 { return copyPointer(t.visualNumber) }

// Issuer returns the field issuer.
func (t Token) Issuer() String64 { return t.issuer }

// GroupId returns a copy of the field group_id, or nil if it is absent.
func (t Token) GroupId() *CiString36 { return copyPointer(t.groupId) }

// Valid returns the field valid.
func (t Token) Valid() bool { return t.valid }

// Whitelist returns the field whitelist.
func (t Token) Whitelist() WhitelistType { return t.whitelist }

// Language returns a copy of the field language, or nil if it is absent.
func (t Token) Language() *String2 { return copyPointer(t.language) }

// DefaultProfileType returns a copy of the field default_profile_type, or nil
// if it is absent.
func (t Token) DefaultProfileType() *ProfileType {
	return copyPointer(t.defaultProfileType)
}

// EnergyContract returns a copy of the field energy_contract, or nil if it is
// absent.
func (t Token) EnergyContract() *EnergyContract {
	return copyPointer(t.energyContract)
}

// LastUpdated returns the field last_updated.
func (t Token) LastUpdated() DateTime { return t.lastUpdated }

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (t Token) String() string {
	text := newClassText("Token")
	text.add("country_code", t.countryCode)
	text.add("party_id", t.partyId)
	text.add("uid", t.uid)
	text.add(tokenTypeField, t.kind)
	text.add("contract_id", t.contractId)
	addOptional(text, "visual_number", t.visualNumber)
	text.add("issuer", t.issuer)
	addOptional(text, "group_id", t.groupId)
	text.addBool("valid", t.valid)
	text.add("whitelist", t.whitelist)
	addOptional(text, "language", t.language)
	addOptional(text, "default_profile_type", t.defaultProfileType)
	addOptional(text, "energy_contract", t.energyContract)
	text.add("last_updated", t.lastUpdated)

	return text.String()
}
