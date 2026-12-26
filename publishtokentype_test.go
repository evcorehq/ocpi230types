//go:build !functional && !integration

package ocpi230types_test

import (
	"testing"

	"github.com/evcorehq/ocpi230types"
)

func TestPublishTokenType(t *testing.T) {
	t.Parallel()

	uid := create(t, ocpi230types.NewCiString36, "012345678")
	number := create(t, ocpi230types.NewString64, "DF000-2001-8999")
	issuer := create(t, ocpi230types.NewString64, "TheNewMotion")
	group := create(t, ocpi230types.NewCiString36, "G1")
	token := create(t, ocpi230types.NewPublishTokenType,
		ocpi230types.PublishTokenTypeFields{
			Uid:          &uid,
			Type:         new(ocpi230types.TokenTypeRFID),
			VisualNumber: &number,
			Issuer:       &issuer,
			GroupId:      &group,
		})

	if *token.Uid() != uid || *token.VisualNumber() != number ||
		*token.Issuer() != issuer || *token.GroupId() != group ||
		*token.Type() != ocpi230types.TokenTypeRFID {
		t.Errorf("got %v", token)
	}

	checkString(t, token, "PublishTokenType{uid: 012345678, type: RFID, "+
		"visual_number: DF000-2001-8999, issuer: TheNewMotion, group_id: G1}")
}

func TestNewPublishTokenType_ChecksTheFieldsThatAreSet(t *testing.T) {
	t.Parallel()

	uid := create(t, ocpi230types.NewCiString36, "012345678")
	number := create(t, ocpi230types.NewString64, "DF000-2001-8999")

	var fields ocpi230types.PublishTokenTypeFields

	_, err := ocpi230types.NewPublishTokenType(fields)
	checkErrors(t, err, "uid"+empty)

	fields.GroupId = &uid
	create(t, ocpi230types.NewPublishTokenType, fields)

	fields.Uid, fields.VisualNumber = &uid, &number
	_, err = ocpi230types.NewPublishTokenType(fields)
	checkErrors(t, err, "type"+empty, "issuer"+empty)

	fields.Type, fields.Issuer = new(ocpi230types.TokenType("\t")), &number
	_, err = ocpi230types.NewPublishTokenType(fields)
	checkErrors(t, err, "type")
}
