// Package ocpi230types implements the classes, the enums and the base types
// that the modules of OCPI 2.3.0 Edition 2 define.
//
// The package is in development. The plan in docs/plans/types-library.md lists
// the work.
//
// # Strings
//
// Each length of string is a type, for example [String64] for string(64).
// [String] has no maximum length. The CiString types, for example [CiString3],
// follow the same pattern and ignore case: compare two values with Equal. A
// length is added together with the first class that uses it.
//
// # Numbers, dates and URLs
//
// A [Number] is an exact decimal, not a float64. Create it from the text of the
// JSON number, and read it with String.
//
// A [DateTime] is always in UTC: a text with an offset is refused. A [URL]
// needs a scheme.
//
// # Enums
//
// Each enum of the spec is a string type with typed constants, an IsValid
// method, a String method and a Parse<Type> function, for example [Role],
// [RoleCPO] and [ParseRole]. An OpenEnum, such as [ImageCategory], also accepts
// values that the spec does not list, so it has IsKnown in place of IsValid.
//
// # Classes
//
// Each class of the spec has a struct with its fields, a constructor that
// checks them, and one accessor for each field, for example [PriceFields],
// [NewPrice] and [Price.BeforeTaxes]. An optional field is a pointer, and nil
// leaves it out. A value never changes after its constructor returns.
//
// A constructor cannot tell a required field that is missing from one with an
// empty value. The code that reads the JSON checks that the field is there.
//
// # Errors
//
// A constructor returns a [*ValidationError] for each rule that the input
// breaks. It wraps [ErrEmptyValue] or [ErrInvalidValue], and names the field,
// the rule and the section of the spec. [ValidationErrors] returns all of them.
// The error text gives the length of the refused value, never the value.
package ocpi230types
