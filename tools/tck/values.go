package tck

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
)

// flagType is one of the five flag types the Evaluation API exposes. The
// feature files name it in the "Given a <type>-flag" step, and it decides both
// which client method resolves the flag and how the expected values in the
// scenario are parsed.
type flagType string

const (
	typeBoolean flagType = "Boolean"
	typeString  flagType = "String"
	typeInteger flagType = "Integer"
	typeFloat   flagType = "Float"
	typeObject  flagType = "Object"
)

var allFlagTypes = []flagType{typeBoolean, typeString, typeInteger, typeFloat, typeObject}

// The two value types a context table may declare on top of the five the
// Evaluation API exposes.
//
// Neither names a flag type, and neither could: there is no Long accessor to
// ask a flag for, and no StringList one. They exist because a context table is
// where a scenario reaches for the types a targeting operator takes rather than
// the types a flag resolves to.
const (
	contextTypeLong       = "Long"
	contextTypeStringList = "StringList"
)

// parseFlagType resolves the type named in a scenario, case-insensitively.
func parseFlagType(raw string) (flagType, error) {
	for _, t := range allFlagTypes {
		if strings.EqualFold(string(t), raw) {
			return t, nil
		}
	}
	return "", fmt.Errorf("unknown flag type %q: expected one of %s", raw, strings.Join(flagTypeNames(), ", "))
}

// flagTypeNames lists the flag types for a failure message, in declaration
// order.
func flagTypeNames() []string {
	names := make([]string, len(allFlagTypes))
	for i, t := range allFlagTypes {
		names[i] = string(t)
	}
	return names
}

// parseValue converts a value written in a scenario into the Go type the
// Evaluation API uses for this flag type.
//
// Everything in Gherkin is a string, so this is where "0.5" becomes a float64
// and "{}" becomes an empty object. Parsing per declared type rather than
// guessing is what keeps the integer and float scenarios distinguishable: "1"
// is an int64 in an Integer scenario and a float64 in a Float one.
func (t flagType) parseValue(raw string) (any, error) {
	switch t {
	case typeBoolean:
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("%q is not a boolean: %w", raw, err)
		}
		return v, nil
	case typeString:
		return raw, nil
	case typeInteger:
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not an integer: %w", raw, err)
		}
		return v, nil
	case typeFloat:
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a float: %w", raw, err)
		}
		return v, nil
	case typeObject:
		var v any
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			return nil, fmt.Errorf("%q is not valid JSON: %w", raw, err)
		}
		return v, nil
	default:
		return nil, fmt.Errorf("unknown flag type %q", t)
	}
}

// parseContextValue converts a value written in a context table into the Go
// type an evaluation context attribute carries.
//
// Its vocabulary is parseValue's plus Long and StringList, because a context
// table is where a scenario reaches for the types a targeting operator takes
// rather than the five the Evaluation API resolves.
//
// Java's TCK needs a second conversion rule here that this one does not. There
// an Integer flag default is bounded to 32 bits, because getIntegerDetails
// cannot be asked for more, and a context entry has to widen past that bound
// instead of failing: nothing reads a context entry back through an accessor,
// and a targeting operator may hash 4294967295. Go's IntValueDetails already
// takes an int64, so parseValue is 64 bits wide to begin with and there is
// nothing left for a context entry to widen. Long is therefore accepted as a
// synonym rather than as a wider type, so that a table written against another
// language's TCK runs here unchanged.
func parseContextValue(raw, rawType string) (any, error) {
	switch {
	case strings.EqualFold(rawType, contextTypeLong):
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%q is not a long: %w", raw, err)
		}
		return v, nil
	case strings.EqualFold(rawType, contextTypeStringList):
		return parseStringList(raw), nil
	}

	typ, err := parseFlagType(rawType)
	if err != nil {
		return nil, fmt.Errorf("unknown context value type %q: expected one of %s, %s, %s",
			rawType, strings.Join(flagTypeNames(), ", "), contextTypeLong, contextTypeStringList)
	}
	return typ.parseValue(raw)
}

// parseStringList splits a comma-separated cell into the list a targeting
// operator reads.
//
// An empty cell is the empty list and not a list holding one empty string: a
// scenario leaving the column blank is saying the key carries no entries, and
// an operator asked whether "" is among them would otherwise answer yes.
func parseStringList(raw string) []string {
	if raw == "" {
		return []string{}
	}

	parts := strings.Split(raw, ",")
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}
	return parts
}

// valuesEqual compares an expected value from a scenario with what a provider
// actually resolved.
//
// Numbers are compared numerically rather than by Go type. A provider that
// deserialises its backend's JSON hands back float64 for every number, so the
// 100 inside object-flag arrives as float64(100) from one provider and
// int64(100) from another while both are correct. Type distinctness is asserted
// where it belongs — by requesting a flag as a specific type and checking the
// error code — not by accident of how a number was boxed.
func valuesEqual(expected, actual any) bool {
	if en, ok := asNumber(expected); ok {
		an, ok := asNumber(actual)
		// A nil number is NaN, which equals nothing.
		return ok && en != nil && an != nil && en.Cmp(an) == 0
	}
	if em, ok := expected.(map[string]any); ok {
		am, ok := actual.(map[string]any)
		if !ok || len(em) != len(am) {
			return false
		}
		for k, ev := range em {
			av, present := am[k]
			if !present || !valuesEqual(ev, av) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(expected, actual)
}

// asNumber reports a numeric value exactly, and whether it was numeric at all.
// The number is nil for NaN. Booleans are deliberately not numeric.
func asNumber(v any) (*big.Float, bool) {
	value := reflect.ValueOf(v)
	switch value.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return new(big.Float).SetInt64(value.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return new(big.Float).SetUint64(value.Uint()), true
	case reflect.Float32, reflect.Float64:
		if math.IsNaN(value.Float()) {
			return nil, true
		}
		return big.NewFloat(value.Float()), true
	default:
		return nil, false
	}
}

// describeValue renders a value for a failure message, including its Go type,
// because "expected 100 but got 100" is the single most confusing failure a
// cross-language conformance suite can produce.
func describeValue(v any) string {
	if v == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%v (%T)", v, v)
}

// objectMember looks up a member of a resolved structured value.
//
// Object values cross the provider boundary as any, and providers differ in
// what they put behind it. A plain map is the common case; anything else is
// funnelled through JSON so that a provider returning a struct still works
// without the TCK knowing its type.
func objectMember(object any, key string) (any, bool, error) {
	if m, ok := object.(map[string]any); ok {
		v, present := m[key]
		return v, present, nil
	}

	encoded, err := json.Marshal(object)
	if err != nil {
		return nil, false, fmt.Errorf(
			"resolved object value is a %T, which is neither a map[string]any nor JSON-encodable, "+
				"so member %q cannot be read: %w", object, key, err)
	}

	var m map[string]any
	if err := json.Unmarshal(encoded, &m); err != nil {
		return nil, false, fmt.Errorf(
			"resolved object value is a %T that does not encode to a JSON object, "+
				"so member %q cannot be read: %w", object, key, err)
	}

	v, present := m[key]
	return v, present, nil
}
