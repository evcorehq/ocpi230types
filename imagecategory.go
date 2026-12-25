package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ImageCategory("")

// ImageCategory is the OCPI 2.3.0 OpenEnum ImageCategory: "The category of an
// image to obtain the correct usage in a user presentation."
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, ImageCategory OpenEnum.
type ImageCategory string

// The values of [ImageCategory] that OCPI 2.3.0 Edition 2 lists in Locations,
// ImageCategory OpenEnum.
const (
	// ImageCategoryCharger is "CHARGER": "Photo of the physical device that
	// contains one or more EVSEs."
	ImageCategoryCharger ImageCategory = "CHARGER"
	// ImageCategoryEntrance is "ENTRANCE": "Location entrance photo. Should
	// show the car entrance to the location from street side."
	ImageCategoryEntrance ImageCategory = "ENTRANCE"
	// ImageCategoryLocation is "LOCATION": "Location overview photo."
	ImageCategoryLocation ImageCategory = "LOCATION"
	// ImageCategoryNetwork is "NETWORK": "Logo of an associated roaming
	// network to be displayed with the EVSE for example in lists, maps and
	// detailed information views."
	ImageCategoryNetwork ImageCategory = "NETWORK"
	// ImageCategoryOperator is "OPERATOR": "Logo of the charge point operator,
	// for example a municipality, to be displayed in the EVSEs detailed
	// information view or in lists and maps, if no network logo is present."
	ImageCategoryOperator ImageCategory = "OPERATOR"
	// ImageCategoryOther is "OTHER": "Other".
	ImageCategoryOther ImageCategory = "OTHER"
	// ImageCategoryOwner is "OWNER": "Logo of the charge point owner, for
	// example a local store, to be displayed in the EVSEs detailed information
	// view."
	ImageCategoryOwner ImageCategory = "OWNER"
)

// IsKnown reports whether the spec lists the value.
func (i ImageCategory) IsKnown() bool {
	switch i {
	case ImageCategoryCharger, ImageCategoryEntrance, ImageCategoryLocation,
		ImageCategoryNetwork, ImageCategoryOperator, ImageCategoryOther,
		ImageCategoryOwner:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (i ImageCategory) String() string { return string(i) }

// ParseImageCategory returns the [ImageCategory] whose value is input. It
// accepts a value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseImageCategory(input string) (ImageCategory, error) {
	return parseOpenEnum[ImageCategory](
		input, "ImageCategory", "Locations, ImageCategory",
	)
}
