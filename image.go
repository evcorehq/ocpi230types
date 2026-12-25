package ocpi230types

import (
	"errors"
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*Image)(nil)

// ImageFields holds the fields of an [Image]. Create each value with its own
// constructor. A nil pointer leaves an optional field out.
type ImageFields struct {
	// Url is url, URL, required: "URL from where the image data can be fetched
	// through a web browser."
	Url URL
	// Thumbnail is thumbnail, URL, optional: "URL from where a thumbnail of
	// the image can be fetched through a webbrowser."
	Thumbnail *URL
	// Category is category, [ImageCategory], required: "Describes what the
	// image is used for."
	Category ImageCategory
	// Type is type, CiString(4), required: "Image type like: gif, jpeg, png,
	// svg."
	Type CiString4
	// Width is width, int(5), optional: "Width of the full scale image."
	Width *int
	// Height is height, int(5), optional: "Height of the full scale image."
	Height *int
}

// Image is the OCPI 2.3.0 class Image: "This class references an image related
// to an EVSE in terms of a file name or url."
//
// The spec does not define int(5), the type of the width and the height, so
// there is no upper limit.
//
// Do not compare two Image values with ==, because an optional field is a
// pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, Image class.
type Image struct {
	url       URL
	thumbnail *URL
	category  ImageCategory
	imageType CiString4
	width     *int
	height    *int
}

// NewImage creates an [Image].
//
// It returns an error that joins one [*ValidationError] for each broken rule.
// Each one wraps [ErrInvalidValue]:
//   - Category is not text that [ParseImageCategory] accepts.
//   - Width or Height is negative.
func NewImage(fields ImageFields) (Image, error) {
	_, categoryErr := ParseImageCategory(fields.Category.String())

	err := errors.Join(
		inField("category", categoryErr),
		checkSize("width", fields.Width),
		checkSize("height", fields.Height),
	)
	if err != nil {
		return Image{}, err
	}

	return Image{
		url:       fields.Url,
		thumbnail: copyPointer(fields.Thumbnail),
		category:  fields.Category,
		imageType: fields.Type,
		width:     copyPointer(fields.Width),
		height:    copyPointer(fields.Height),
	}, nil
}

// checkSize returns an error if size, the width or the height of an image, is
// negative.
func checkSize(field string, size *int) error {
	const smallest = 0

	if size == nil || *size >= smallest {
		return nil
	}

	return inField(field, refused(
		"int(5)", strconv.Itoa(*size), "the size cannot be negative",
		"Locations, Image",
	))
}

// Url returns the field url.
func (i Image) Url() URL { return i.url }

// Thumbnail returns a copy of the field thumbnail, or nil if it is absent.
func (i Image) Thumbnail() *URL { return copyPointer(i.thumbnail) }

// Category returns the field category.
func (i Image) Category() ImageCategory { return i.category }

// Type returns the field type, such as "png".
func (i Image) Type() CiString4 { return i.imageType }

// Width returns a copy of the field width, or nil if it is absent.
func (i Image) Width() *int { return copyPointer(i.width) }

// Height returns a copy of the field height, or nil if it is absent.
func (i Image) Height() *int { return copyPointer(i.height) }

// String returns the fields that are set, for debugging. The format may change;
// do not parse it.
func (i Image) String() string {
	text := newClassText("Image")
	text.add("url", i.url)
	addOptional(text, "thumbnail", i.thumbnail)
	text.add("category", i.category)
	text.add("type", i.imageType)
	text.addOptionalInt("width", i.width)
	text.addOptionalInt("height", i.height)

	return text.String()
}
