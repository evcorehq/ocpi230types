package ocpi230types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*PublishTokenType)(nil)

// tokenTypeField is the spec name of the field with the type of a token.
const tokenTypeField = "type"

// PublishTokenTypeFields holds the fields of a [PublishTokenType]. Create each
// value with its own constructor. A nil pointer leaves an optional field out.
type PublishTokenTypeFields struct {
	// Uid is uid, CiString(36), optional: "Unique ID by which this Token can
	// be identified."
	Uid *CiString36
	// Type is type, [TokenType], optional: "Type of the token."
	Type *TokenType
	// VisualNumber is visual_number, string(64), optional: "Visual readable
	// number/identification as printed on the Token (RFID card)."
	VisualNumber *String64
	// Issuer is issuer, string(64), optional: "Issuing company, most of the
	// times the name of the company printed on the token (RFID card), not
	// necessarily the eMSP."
	Issuer *String64
	// GroupId is group_id, CiString(36), optional: "This ID groups a couple
	// of tokens. This can be used to make two or more tokens work as one."
	GroupId *CiString36
}

// PublishTokenType is the OCPI 2.3.0 class PublishTokenType: "Defines the set
// of values that identify a token to which a Location might be published."
//
// Do not compare two PublishTokenType values with ==, because an optional
// field is a pointer. Compare the fields.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, PublishTokenType class.
type PublishTokenType struct {
	uid          *CiString36
	kind         *TokenType
	visualNumber *String64
	issuer       *String64
	groupId      *CiString36
}

// NewPublishTokenType creates a [PublishTokenType].
//
// It returns an error that joins one [*ValidationError] for each broken rule:
//   - [ErrEmptyValue] if Uid, VisualNumber and GroupId are all nil.
//   - ErrEmptyValue if Uid is set and Type is nil.
//   - ErrEmptyValue if VisualNumber is set and Issuer is nil.
//   - [ErrInvalidValue] if Type is not text that [ParseTokenType] accepts.
func NewPublishTokenType(
	fields PublishTokenTypeFields,
) (PublishTokenType, error) {
	err := errors.Join(
		checkOptionalEnum(tokenTypeField, fields.Type, ParseTokenType),
		checkTokenFields(&fields),
	)
	if err != nil {
		return PublishTokenType{}, err
	}

	return PublishTokenType{
		uid:          copyPointer(fields.Uid),
		kind:         copyPointer(fields.Type),
		visualNumber: copyPointer(fields.VisualNumber),
		issuer:       copyPointer(fields.Issuer),
		groupId:      copyPointer(fields.GroupId),
	}, nil
}

// checkTokenFields checks which fields are set.
func checkTokenFields(fields *PublishTokenTypeFields) error {
	const section = "Locations, PublishTokenType"

	var errs []error

	if fields.Uid == nil && fields.VisualNumber == nil &&
		fields.GroupId == nil {
		errs = append(errs, inField("uid", refused(
			"CiString(36)", "", "At least one of the following fields SHALL "+
				"be set: uid, visual_number, or group_id", section,
		)))
	}

	if fields.Uid != nil && fields.Type == nil {
		errs = append(errs, inField(tokenTypeField, refused(
			"TokenType", "", "When uid is set, type SHALL also be set", section,
		)))
	}

	if fields.VisualNumber != nil && fields.Issuer == nil {
		errs = append(errs, inField("issuer", refused(
			"string(64)", "", "When visual_number is set, issuer SHALL also "+
				"be set", section,
		)))
	}

	return errors.Join(errs...)
}

// Uid returns a copy of the field uid, or nil if it is absent.
func (p PublishTokenType) Uid() *CiString36 { return copyPointer(p.uid) }

// Type returns a copy of the field type, or nil if it is absent.
func (p PublishTokenType) Type() *TokenType { return copyPointer(p.kind) }

// VisualNumber returns a copy of the field visual_number, or nil if it is
// absent.
func (p PublishTokenType) VisualNumber() *String64 {
	return copyPointer(p.visualNumber)
}

// Issuer returns a copy of the field issuer, or nil if it is absent.
func (p PublishTokenType) Issuer() *String64 { return copyPointer(p.issuer) }

// GroupId returns a copy of the field group_id, or nil if it is absent.
func (p PublishTokenType) GroupId() *CiString36 {
	return copyPointer(p.groupId)
}

// String returns the fields that are set, for debugging. The format may
// change; do not parse it.
func (p PublishTokenType) String() string {
	text := newClassText("PublishTokenType")
	addOptional(text, "uid", p.uid)
	addOptional(text, tokenTypeField, p.kind)
	addOptional(text, "visual_number", p.visualNumber)
	addOptional(text, "issuer", p.issuer)
	addOptional(text, "group_id", p.groupId)

	return text.String()
}
