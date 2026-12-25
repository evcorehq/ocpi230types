//go:build !functional && !integration

package ocpi230types_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpi230types"
)

// imageFields returns the fields of a valid image, all set.
func imageFields(t *testing.T) ocpi230types.ImageFields {
	t.Helper()

	const width, height = 512, 256

	thumbnail := create(t, ocpi230types.NewURL, "https://example.com/t.png")

	return ocpi230types.ImageFields{
		Url:       create(t, ocpi230types.NewURL, "https://example.com/a.png"),
		Thumbnail: &thumbnail,
		Category:  ocpi230types.ImageCategoryOperator,
		Type:      create(t, ocpi230types.NewCiString4, "png"),
		Width:     new(width),
		Height:    new(height),
	}
}

func TestParseImageCategory_AcceptsOtherValues(t *testing.T) {
	t.Parallel()

	const custom = "MASCOT"

	got, err := ocpi230types.ParseImageCategory(custom)
	if err != nil || got.String() != custom || got.IsKnown() {
		t.Errorf("got %q, %v, known %t", got, err, got.IsKnown())
	}

	got, err = ocpi230types.ParseImageCategory("OWNER")
	if err != nil || got != ocpi230types.ImageCategoryOwner || !got.IsKnown() {
		t.Errorf("got %q, %v, known %t", got, err, got.IsKnown())
	}

	got, err = ocpi230types.ParseImageCategory("A\n")
	if !errors.Is(err, ocpi230types.ErrInvalidValue) || got != "" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestImage(t *testing.T) {
	t.Parallel()

	fields := imageFields(t)
	image := create(t, ocpi230types.NewImage, fields)

	if image.Url() != fields.Url || *image.Thumbnail() != *fields.Thumbnail ||
		image.Category() != fields.Category || image.Type() != fields.Type {
		t.Errorf("got %v, want %v", image, fields)
	}

	const want = "Image{url: https://example.com/a.png, " +
		"thumbnail: https://example.com/t.png, category: OPERATOR, " +
		"type: png, width: 512, height: 256}"

	checkString(t, image, want)

	// Nobody can change the class through a pointer.
	*fields.Width = *image.Height()
	*image.Width() = *image.Height()

	checkString(t, image, want)
}

func TestNewImage_ReportsEveryBrokenRule(t *testing.T) {
	t.Parallel()

	const negative = -1

	fields := imageFields(t)
	fields.Category = "\t"
	fields.Width, fields.Height = new(negative), new(negative)

	image, err := ocpi230types.NewImage(fields)
	if image != (ocpi230types.Image{}) {
		t.Errorf("got %v with an error", image)
	}

	const want = `category: invalid value (1 bytes): ` +
		`only printable UTF-8 is allowed ` +
		`(ImageCategory; OCPI 2.3.0, Locations, ImageCategory)
width: invalid value (2 bytes): the size cannot be negative ` +
		`(int(5); OCPI 2.3.0, Locations, Image)
height: invalid value (2 bytes): the size cannot be negative ` +
		`(int(5); OCPI 2.3.0, Locations, Image)`

	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %v", err, want)
	}
}

func TestBusinessDetails(t *testing.T) {
	t.Parallel()

	fields := imageFields(t)
	fields.Thumbnail, fields.Width, fields.Height = nil, nil, nil

	logo := create(t, ocpi230types.NewImage, fields)
	website := create(t, ocpi230types.NewURL, "https://example.com")

	details := create(t, ocpi230types.NewBusinessDetails,
		ocpi230types.BusinessDetailsFields{
			Name:    create(t, ocpi230types.NewString100, "Example"),
			Website: &website,
			Logo:    &logo,
		})

	if details.Name().String() != "Example" || *details.Website() != website ||
		*details.Logo() != logo {
		t.Errorf("got %v", details)
	}

	checkString(t, details, "BusinessDetails{name: Example, "+
		"website: https://example.com, logo: Image{"+
		"url: https://example.com/a.png, category: OPERATOR, type: png}}")
}
