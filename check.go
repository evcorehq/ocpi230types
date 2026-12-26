package ocpi230types

import "regexp"

// textRule names the rule that a text follows: the spec name of its type, the
// rule and the section that states it.
type textRule struct {
	typeName string
	rule     string
	section  string
}

// checkShape returns an error for the field if value does not match shape.
func checkShape(
	field, value string, shape *regexp.Regexp, rule textRule,
) error {
	if shape.MatchString(value) {
		return nil
	}

	return inField(
		field, refused(rule.typeName, value, rule.rule, rule.section),
	)
}

// checkEnum returns an error for the field if parse refuses value. A caller can
// convert any text to an enum type, so each class checks its enums.
func checkEnum[T ~string](
	field string, value T, parse func(input string) (T, error),
) error {
	_, err := parse(string(value))

	return inField(field, err)
}

// checkOptionalEnum does the same for an optional field.
func checkOptionalEnum[T ~string](
	field string, value *T, parse func(input string) (T, error),
) error {
	if value == nil {
		return nil
	}

	return checkEnum(field, *value, parse)
}
