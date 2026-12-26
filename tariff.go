package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Tariff)(nil)

// TariffFields holds the fields of a [Tariff]. Create each value with its own
// constructor. A nil pointer leaves an optional field out.
type TariffFields struct {
	// CountryCode is country_code, CiString(2), required: "ISO-3166 alpha-2
	// country code of the CPO that _owns_ this Tariff."
	CountryCode CiString2
	// PartyId is party_id, CiString(3), required: "ID of the CPO that 'owns'
	// this Tariff (following the ISO-15118 standard)."
	PartyId CiString3
	// Id is id, CiString(36), required: "Uniquely identifies the tariff
	// within the CPO's platform (and suboperator platforms)."
	Id CiString36
	// Currency is currency, string(3), required: "ISO-4217 code of the
	// currency of this tariff."
	Currency String3
	// Type is type, [TariffType], optional: "Defines the type of the tariff.
	// This allows for distinction in case of given Charging Preferences. When
	// omitted, this tariff is valid for all sessions."
	Type *TariffType
	// TariffAltText is tariff_alt_text, items of type [DisplayText], a list
	// that can be empty: "List of multi-language alternative tariff info
	// texts."
	TariffAltText []DisplayText
	// TariffAltUrl is tariff_alt_url, URL, optional: "URL to a web page that
	// contains an explanation of the tariff information in human readable
	// form."
	TariffAltUrl *URL
	// MinPrice is min_price, [PriceLimit], optional: "When this field is set,
	// a Charging Session with this tariff will at least cost this amount."
	MinPrice *PriceLimit
	// MaxPrice is max_price, [PriceLimit], optional: "When this field is set,
	// a Charging Session with this tariff will at most cost this amount."
	MaxPrice *PriceLimit
	// Elements is elements, items of type [TariffElement], a list with at
	// least one item: "List of Tariff Elements."
	Elements []TariffElement
	// TaxIncluded is tax_included, [TaxIncluded], required: "Whether taxes
	// are included in the amounts in this Tariff."
	TaxIncluded TaxIncluded
	// StartDateTime is start_date_time, DateTime, optional: "The time when
	// this tariff becomes active, in UTC."
	StartDateTime *DateTime
	// EndDateTime is end_date_time, DateTime, optional: "The time after which
	// this tariff is no longer valid, in UTC."
	EndDateTime *DateTime
	// EnergyMix is energy_mix, [EnergyMix], optional: "Details on the energy
	// supplied with this tariff."
	EnergyMix *EnergyMix
	// LastUpdated is last_updated, DateTime, required: "Timestamp when this
	// Tariff was last updated (or created)."
	LastUpdated DateTime
}

// Tariff is the OCPI 2.3.0 class Tariff: "A Tariff object consists of a list
// of one or more Tariff Elements, which in turn consist of Price Components."
//
// Spec: OCPI 2.3.0 Edition 2, Tariffs, Tariff class.
type Tariff struct {
	countryCode   CiString2
	partyId       CiString3
	id            CiString36
	currency      String3
	kind          *TariffType
	tariffAltText []DisplayText
	tariffAltUrl  *URL
	minPrice      *PriceLimit
	maxPrice      *PriceLimit
	elements      []TariffElement
	taxIncluded   TaxIncluded
	startDateTime *DateTime
	endDateTime   *DateTime
	energyMix     *EnergyMix
	lastUpdated   DateTime
}

// NewTariff creates a [Tariff].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Elements or TaxIncluded is empty.
//   - ErrEmptyValue or [ErrInvalidValue] if TaxIncluded, or Type if it is set,
//     is a value that the spec does not list.
func NewTariff(fields TariffFields) (Tariff, error) {
	err := errors.Join(
		checkOptionalEnum(typeField, fields.Type, ParseTariffType),
		checkNotEmpty(
			"elements", "TariffElement", "Tariffs, Tariff",
			len(fields.Elements),
		),
		checkEnum("tax_included", fields.TaxIncluded, ParseTaxIncluded),
	)
	if err != nil {
		return Tariff{}, err
	}

	return Tariff{
		countryCode:   fields.CountryCode,
		partyId:       fields.PartyId,
		id:            fields.Id,
		currency:      fields.Currency,
		kind:          copyPointer(fields.Type),
		tariffAltText: copyList(fields.TariffAltText),
		tariffAltUrl:  copyPointer(fields.TariffAltUrl),
		minPrice:      copyPointer(fields.MinPrice),
		maxPrice:      copyPointer(fields.MaxPrice),
		elements:      copyList(fields.Elements),
		taxIncluded:   fields.TaxIncluded,
		startDateTime: copyPointer(fields.StartDateTime),
		endDateTime:   copyPointer(fields.EndDateTime),
		energyMix:     copyPointer(fields.EnergyMix),
		lastUpdated:   fields.LastUpdated,
	}, nil
}

// CountryCode returns the field country_code.
func (t Tariff) CountryCode() CiString2 { return t.countryCode }

// PartyId returns the field party_id.
func (t Tariff) PartyId() CiString3 { return t.partyId }

// Id returns the field id.
func (t Tariff) Id() CiString36 { return t.id }

// Currency returns the field currency.
func (t Tariff) Currency() String3 { return t.currency }

// Type returns a copy of the field type, or nil if it is absent.
func (t Tariff) Type() *TariffType { return copyPointer(t.kind) }

// TariffAltText returns a copy of the field tariff_alt_text, or nil if the
// list is empty.
func (t Tariff) TariffAltText() []DisplayText {
	return copyList(t.tariffAltText)
}

// TariffAltUrl returns a copy of the field tariff_alt_url, or nil if it is
// absent.
func (t Tariff) TariffAltUrl() *URL { return copyPointer(t.tariffAltUrl) }

// MinPrice returns a copy of the field min_price, or nil if it is absent.
func (t Tariff) MinPrice() *PriceLimit { return copyPointer(t.minPrice) }

// MaxPrice returns a copy of the field max_price, or nil if it is absent.
func (t Tariff) MaxPrice() *PriceLimit { return copyPointer(t.maxPrice) }

// Elements returns a copy of the field elements.
func (t Tariff) Elements() []TariffElement { return copyList(t.elements) }

// TaxIncluded returns the field tax_included.
func (t Tariff) TaxIncluded() TaxIncluded { return t.taxIncluded }

// StartDateTime returns a copy of the field start_date_time, or nil if it is
// absent.
func (t Tariff) StartDateTime() *DateTime {
	return copyPointer(t.startDateTime)
}

// EndDateTime returns a copy of the field end_date_time, or nil if it is
// absent.
func (t Tariff) EndDateTime() *DateTime { return copyPointer(t.endDateTime) }

// EnergyMix returns a copy of the field energy_mix, or nil if it is absent.
func (t Tariff) EnergyMix() *EnergyMix { return copyPointer(t.energyMix) }

// LastUpdated returns the field last_updated.
func (t Tariff) LastUpdated() DateTime { return t.lastUpdated }

// String returns the fields that are set, for debugging. A list shows only its
// length. The format may change; do not parse it.
func (t Tariff) String() string {
	text := newClassText("Tariff")
	text.add("country_code", t.countryCode)
	text.add("party_id", t.partyId)
	text.add("id", t.id)
	text.add("currency", t.currency)
	addOptional(text, typeField, t.kind)
	text.addList("tariff_alt_text", len(t.tariffAltText))
	addOptional(text, "tariff_alt_url", t.tariffAltUrl)
	addOptional(text, "min_price", t.minPrice)
	addOptional(text, "max_price", t.maxPrice)
	text.addList("elements", len(t.elements))
	text.add("tax_included", t.taxIncluded)
	addOptional(text, "start_date_time", t.startDateTime)
	addOptional(text, "end_date_time", t.endDateTime)
	addOptional(text, "energy_mix", t.energyMix)
	text.add("last_updated", t.lastUpdated)

	return text.String()
}
