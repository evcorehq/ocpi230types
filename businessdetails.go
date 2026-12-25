package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*BusinessDetails)(nil)

// BusinessDetailsFields holds the fields of a [BusinessDetails]. Create each
// value with its own constructor. A nil pointer leaves an optional field out.
type BusinessDetailsFields struct {
	// Name is name, string(100), required: "Name of the operator."
	Name String100
	// Website is website, URL, optional: "Link to the operator's website."
	Website *URL
	// Logo is logo, [Image], optional: "Image link to the operator's logo."
	Logo *Image
}

// BusinessDetails is the OCPI 2.3.0 class BusinessDetails: the name, the
// website and the logo of a party.
//
// Do not compare two BusinessDetails values with ==, because an optional field
// is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, BusinessDetails class.
type BusinessDetails struct {
	name    String100
	website *URL
	logo    *Image
}

// NewBusinessDetails creates a [BusinessDetails]. The spec states no rule
// between the fields, so the error is always nil.
func NewBusinessDetails(
	fields BusinessDetailsFields,
) (BusinessDetails, error) {
	return BusinessDetails{
		name:    fields.Name,
		website: copyPointer(fields.Website),
		logo:    copyPointer(fields.Logo),
	}, nil
}

// Name returns the field name.
func (b BusinessDetails) Name() String100 { return b.name }

// Website returns a copy of the field website, or nil if it is absent.
func (b BusinessDetails) Website() *URL { return copyPointer(b.website) }

// Logo returns a copy of the field logo, or nil if it is absent.
func (b BusinessDetails) Logo() *Image { return copyPointer(b.logo) }

// String returns the fields that are set, for debugging. The format may change;
// do not parse it.
func (b BusinessDetails) String() string {
	text := newClassText("BusinessDetails")
	text.add("name", b.name)
	addOptional(text, "website", b.website)
	addOptional(text, "logo", b.logo)

	return text.String()
}
