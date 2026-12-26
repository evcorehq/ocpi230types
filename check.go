package ocpi230types

import (
	"errors"
	"regexp"
	"strconv"
)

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

// checkEnums does the same for each item of a list.
func checkEnums[T ~string](
	field string, values []T, parse func(input string) (T, error),
) error {
	errs := make([]error, len(values))
	for i, value := range values {
		errs[i] = checkEnum(itemOf(field, i), value, parse)
	}

	return errors.Join(errs...)
}

// itemOf returns the path of an item of a list, for example "evses[0]".
func itemOf(field string, index int) string {
	return field + "[" + strconv.Itoa(index) + "]"
}

// checkPercentage returns an error for the field if value is not between 0 and
// 100.
func checkPercentage(field string, value Number, section string) error {
	const lowest, highest = 0, 100

	if value.isBetween(lowest, highest) {
		return nil
	}

	return inField(field, refused(
		numberType, value.String(), "the percentage must be 0 to 100", section,
	))
}
