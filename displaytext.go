package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*DisplayText)(nil)

// DisplayTextFields holds the fields of a [DisplayText]. Create each value with
// its own constructor.
type DisplayTextFields struct {
	// Language is language, string(2), required: "Language Code ISO 639-1."
	// The constructor does not check it against the ISO list.
	Language String2
	// Text is text, string(512), required: "Text to be displayed to a end
	// user. No markup, html etc. allowed." The constructor does not look for
	// markup, because the spec does not define it.
	Text String512
}

// DisplayText is the OCPI 2.3.0 class DisplayText: a text for a driver, in one
// language.
//
// Spec: OCPI 2.3.0 Edition 2, Types, DisplayText class.
type DisplayText struct {
	language String2
	text     String512
}

// NewDisplayText creates a [DisplayText].
//
// The spec states no rule between the fields, so the error is always nil. Every
// class constructor returns an error, so that a rule of a later edition does
// not change the signature.
func NewDisplayText(fields DisplayTextFields) (DisplayText, error) {
	return DisplayText{language: fields.Language, text: fields.Text}, nil
}

// Language returns the field language.
func (d DisplayText) Language() String2 { return d.language }

// Text returns the field text.
func (d DisplayText) Text() String512 { return d.text }

// String returns the fields for debugging. The format may change; do not parse
// it.
func (d DisplayText) String() string {
	text := newClassText("DisplayText")
	text.add("language", d.language)
	text.add("text", d.text)

	return text.String()
}
