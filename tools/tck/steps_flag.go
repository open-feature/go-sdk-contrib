package tck

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

// registerFlagSteps binds the steps that declare, evaluate and assert flags.
func registerFlagSteps(ctx *godog.ScenarioContext) {
	ctx.Step(`^an? ([A-Za-z]+)-flag with key "([^"]*)" and a default value "([^"]*)"$`, aFlagWithKeyAndDefault)
	ctx.Step(`^a context containing a targeting key with value "([^"]*)"$`, aContextContainingATargetingKey)
	ctx.Step(`^a context with the following keys:$`, aContextWithTheFollowingKeys)
	ctx.Step(`^a context containing a key "([^"]*)", with type "([^"]*)" and with value "([^"]*)"$`,
		aContextContainingAKey)
	ctx.Step(`^a context containing a nested property with outer key "([^"]*)" and inner key "([^"]*)", with value "([^"]*)"$`,
		aContextContainingANestedProperty)
	ctx.Step(`^the flag was evaluated with details$`, theFlagWasEvaluatedWithDetails)
	ctx.Step(`^the resolved details value should be "([^"]*)"$`, theResolvedValueShouldBe)
	ctx.Step(`^the variant should be "([^"]*)"$`, theVariantShouldBe)
	ctx.Step(`^the reason should be "([^"]*)"$`, theReasonShouldBe)
	ctx.Step(`^the error-code should be "([^"]*)"$`, theErrorCodeShouldBe)
	ctx.Step(`^the error message should be empty$`, theErrorMessageShouldBeEmpty)
	ctx.Step(`^no exception should have been thrown$`, noExceptionShouldHaveBeenThrown)
	ctx.Step(`^the resolved object value should contain$`, theResolvedObjectValueShouldContain)
	ctx.Step(`^the resolved value is remembered$`, theResolvedValueIsRemembered)
	ctx.Step(`^the resolved details value should have changed$`, theResolvedValueShouldHaveChanged)
	ctx.Step(`^the resolved metadata should contain$`, theResolvedMetadataShouldContain)
	ctx.Step(`^the resolved metadata is empty$`, theResolvedMetadataIsEmpty)
	ctx.Step(`^the flag was modified$`, theFlagWasModified)
}

// aFlagWithKeyAndDefault declares the flag the scenario is about, along with
// the type it is requested as. The two are independent on purpose: most of
// errors.feature asks for a flag as a type it is not.
func aFlagWithKeyAndDefault(ctx context.Context, rawType, key, rawDefault string) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}

	typ, err := parseFlagType(rawType)
	if err != nil {
		return err
	}

	defaultValue, err := typ.parseValue(rawDefault)
	if err != nil {
		return fmt.Errorf("default value for flag %q: %w", key, err)
	}

	state.flag = &flagUnderTest{key: key, typ: typ, defaultValue: defaultValue}
	return nil
}

// aContextContainingATargetingKey builds the evaluation context the following
// evaluation is made with.
//
// The wording is Appendix B's, verbatim: the expression is copied rather than
// paraphrased so that the languages' suites do not diverge.
//
// A scenario with no such step evaluates with the zero EvaluationContext, which
// is not the same as this step with an empty value: "no context supplied" is a
// case the @targeting scenarios assert.
func aContextContainingATargetingKey(ctx context.Context, targetingKey string) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}

	state.evalContext = openfeature.NewEvaluationContext(targetingKey, state.evalContext.Attributes())
	return nil
}

// aContextWithTheFollowingKeys adds several typed entries to the evaluation
// context at once.
//
// The table form of the step above, for a scenario whose targeting depends on
// more than one key. Its type vocabulary is parseContextValue's, which is wider
// than the five types a flag resolves to, because a table is where a scenario
// reaches for the types a targeting operator takes.
//
// The context is rebuilt rather than added to, openfeature.EvaluationContext
// being immutable by construction, and rebuilding is where an earlier statement
// can be lost: a targeting key set before this step and the entries of an
// earlier table are both carried over deliberately.
func aContextWithTheFollowingKeys(ctx context.Context, table *godog.Table) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}

	rows, err := dataRows(table, "key", "type", "value")
	if err != nil {
		return err
	}

	attributes := state.evalContext.Attributes()
	targetingKey := state.evalContext.TargetingKey()

	for _, row := range rows {
		key, rawType, rawValue := row[0], row[1], row[2]

		value, err := parseContextValue(rawValue, rawType)
		if err != nil {
			return fmt.Errorf("context key %q: %w", key, err)
		}

		// The SDK keeps the targeting key beside the attributes rather than
		// among them, so a row naming it has to be routed there: left in the
		// map, the provider would see an attribute called targetingKey and no
		// targeting key at all. A row is the later statement about it, so it
		// overrides one an earlier step set.
		if key == openfeature.TargetingKey {
			text, ok := value.(string)
			if !ok {
				return fmt.Errorf("the %s row declares type %q, but a targeting key is a string",
					openfeature.TargetingKey, rawType)
			}
			targetingKey = text
			continue
		}

		attributes[key] = value
	}

	state.evalContext = openfeature.NewEvaluationContext(targetingKey, attributes)
	return nil
}

// aContextContainingAKey adds one typed entry to the evaluation context, with
// the table step's type vocabulary.
func aContextContainingAKey(ctx context.Context, key, rawType, rawValue string) error {
	value, err := parseContextValue(rawValue, rawType)
	if err != nil {
		return fmt.Errorf("context key %q: %w", key, err)
	}
	return addContextAttribute(ctx, key, value)
}

// aContextContainingANestedProperty adds a structure holding one string entry.
func aContextContainingANestedProperty(ctx context.Context, outerKey, innerKey, value string) error {
	return addContextAttribute(ctx, outerKey, map[string]any{innerKey: value})
}

// addContextAttribute rebuilds the immutable evaluation context with one more
// attribute, keeping its targeting key.
func addContextAttribute(ctx context.Context, key string, value any) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}

	attributes := state.evalContext.Attributes()
	attributes[key] = value
	state.evalContext = openfeature.NewEvaluationContext(state.evalContext.TargetingKey(), attributes)
	return nil
}

// theFlagWasEvaluatedWithDetails resolves the declared flag through the typed
// client method matching its declared type.
func theFlagWasEvaluatedWithDetails(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	client, err := state.requireClient()
	if err != nil {
		return err
	}
	flag, err := state.requireFlag()
	if err != nil {
		return err
	}

	state.last = evaluate(ctx, client, flag, state.evalContext)
	return nil
}

// evaluate performs one typed evaluation, recording a panic rather than letting
// it unwind.
//
// A panic is the Go analogue of the thrown exception the feature files forbid:
// an unhandled failure escaping a flag evaluation takes the host application
// down. A returned error is not that — in Go an errored evaluation returns both
// the code default and a non-nil error, which is the normal, correct shape.
//
// evalCtx is whatever the scenario built with "a context containing a targeting
// key", and the zero value when it built none. Passing it rather than an empty
// literal is what makes the context reach the provider at all; discarding it
// here would let a provider that mishandles any context pass the whole suite.
func evaluate(
	ctx context.Context,
	client *openfeature.Client,
	flag *flagUnderTest,
	evalCtx openfeature.EvaluationContext,
) (result *evaluation) {
	result = &evaluation{}

	defer func() {
		if v := recover(); v != nil {
			result.panicked = true
			result.panicValue = v
		}
	}()

	switch flag.typ {
	case typeBoolean:
		details, err := client.BooleanValueDetails(ctx, flag.key, flag.defaultValue.(bool), evalCtx)
		fill(result, details.Value, details.ResolutionDetail, err)
	case typeString:
		details, err := client.StringValueDetails(ctx, flag.key, flag.defaultValue.(string), evalCtx)
		fill(result, details.Value, details.ResolutionDetail, err)
	case typeInteger:
		details, err := client.IntValueDetails(ctx, flag.key, flag.defaultValue.(int64), evalCtx)
		fill(result, details.Value, details.ResolutionDetail, err)
	case typeFloat:
		details, err := client.FloatValueDetails(ctx, flag.key, flag.defaultValue.(float64), evalCtx)
		fill(result, details.Value, details.ResolutionDetail, err)
	case typeObject:
		details, err := client.ObjectValueDetails(ctx, flag.key, flag.defaultValue, evalCtx)
		fill(result, details.Value, details.ResolutionDetail, err)
	default:
		result.err = fmt.Errorf("unknown flag type %q", flag.typ)
	}

	return result
}

// errorSuffix appends the error the client returned, when there was one, to a
// value mismatch. A code default where a resolved value was expected almost
// always arrives with an error explaining why.
func errorSuffix(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf(" (the client also returned: %v)", err)
}

func fill(result *evaluation, value any, detail openfeature.ResolutionDetail, err error) {
	result.value = value
	result.variant = detail.Variant
	result.reason = detail.Reason
	result.errorCode = detail.ErrorCode
	result.errorMessage = detail.ErrorMessage
	result.metadata = detail.FlagMetadata
	result.err = err
}

func theResolvedValueShouldBe(ctx context.Context, raw string) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	flag, err := state.requireFlag()
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	expected, err := flag.typ.parseValue(raw)
	if err != nil {
		return fmt.Errorf("expected value for flag %q: %w", flag.key, err)
	}

	if !valuesEqual(expected, result.value) {
		return fmt.Errorf("flag %q resolved to %s, expected %s%s",
			flag.key, describeValue(result.value), describeValue(expected), errorSuffix(result.err))
	}
	return nil
}

func theVariantShouldBe(ctx context.Context, expected string) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	if result.variant != expected {
		return fmt.Errorf("variant was %q, expected %q. A variant that does not survive the trip "+
			"from the backend is one of the easiest parts of the contract to drop",
			result.variant, expected)
	}
	return nil
}

func theReasonShouldBe(ctx context.Context, expected string) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	if string(result.reason) != expected {
		return fmt.Errorf("reason was %q, expected %q", result.reason, expected)
	}
	return nil
}

// theErrorCodeShouldBe asserts the reported error code, where the empty string
// means the evaluation succeeded: no error code, and no error returned. The SDK
// returns a before hook's error without a code.
func theErrorCodeShouldBe(ctx context.Context, expected string) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	if string(result.errorCode) != expected {
		if expected == "" {
			return fmt.Errorf("error-code was %q, expected none", result.errorCode)
		}
		if result.errorCode == "" {
			return fmt.Errorf("no error-code was reported, expected %q. Returning the code default "+
				"without an error code leaves the application unable to tell that anything went wrong",
				expected)
		}
		return fmt.Errorf("error-code was %q, expected %q", result.errorCode, expected)
	}
	if expected == "" && result.err != nil {
		return fmt.Errorf("no error-code was reported, but the evaluation returned an error: %w",
			result.err)
	}
	return nil
}

// theErrorMessageShouldBeEmpty asserts that a successful evaluation carried no
// error message (requirement 2.3.2).
func theErrorMessageShouldBeEmpty(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	if result.errorMessage != "" {
		return fmt.Errorf("error message was %q, expected none. A resolved value and an error message "+
			"together are two contradictory signals, and the application cannot tell which to believe",
			result.errorMessage)
	}
	return nil
}

// noExceptionShouldHaveBeenThrown asserts that nothing the scenario asked of
// the provider panicked: the evaluation, and any direct Shutdown or Init the
// lifecycle steps made.
//
// Go has no exceptions, and the error an evaluation returns is not one: an
// errored evaluation correctly returns the code default alongside a non-nil
// error. The behaviour the feature files forbid — an unhandled failure
// escaping the provider and taking the application down — is a panic here.
// The returned errors that do count are those of the lifecycle calls, Init's and
// ShutdownWithContext's, for the reason given on lifecycleCall.err.
//
// The lifecycle calls are checked first: they precede the evaluation in every
// scenario that has both, and a scenario about shutdown alone has no
// evaluation at all.
func noExceptionShouldHaveBeenThrown(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}

	for _, call := range state.lifecycle {
		if call.panicked {
			return fmt.Errorf("the provider panicked in %s: %v. The application runs a provider's %s "+
				"during its own startup or shutdown, where an unhandled failure is least welcome",
				call.operation, call.panicValue, call.operation)
		}
		if call.err != nil && call.operation == lifecycleShutdown {
			return fmt.Errorf("the provider's Shutdown returned an error: %v", call.err)
		}
		if call.err != nil {
			return fmt.Errorf("the provider's %s returned an error: %v. After a shutdown a provider "+
				"reverts to its uninitialised state (requirement 2.5.2), so initialising it again "+
				"must succeed rather than find a client it discarded and never recreated",
				call.operation, call.err)
		}
	}

	if state.last == nil {
		if len(state.lifecycle) > 0 {
			return nil
		}
		return errors.New("nothing has been evaluated, shut down or initialised in this scenario: " +
			"a \"When the flag was evaluated with details\" or \"When the provider is shut down\" " +
			"step must come first")
	}

	if state.last.panicked {
		return fmt.Errorf("the evaluation panicked: %v. A flag evaluation must always return a "+
			"value and an error code, never panic", state.last.panicValue)
	}
	return nil
}

// theResolvedObjectValueShouldContain asserts members of a structured value,
// each with its own expected type.
func theResolvedObjectValueShouldContain(ctx context.Context, table *godog.Table) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	rows, err := dataRows(table, "key", "type", "value")
	if err != nil {
		return err
	}

	for _, row := range rows {
		key, rawType, rawValue := row[0], row[1], row[2]

		typ, err := parseFlagType(rawType)
		if err != nil {
			return fmt.Errorf("member %q: %w", key, err)
		}
		expected, err := typ.parseValue(rawValue)
		if err != nil {
			return fmt.Errorf("member %q: %w", key, err)
		}

		actual, present, err := objectMember(result.value, key)
		if err != nil {
			return err
		}
		if !present {
			return fmt.Errorf("resolved object value has no member %q", key)
		}
		if !valuesEqual(expected, actual) {
			return fmt.Errorf("object member %q was %s, expected %s",
				key, describeValue(actual), describeValue(expected))
		}
	}

	return nil
}

// theResolvedValueIsRemembered stores the current value so that a later step
// can assert it changed.
func theResolvedValueIsRemembered(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	state.remembered = result.value
	state.hasMemory = true
	return nil
}

// theResolvedValueShouldHaveChanged asserts that re-evaluation produced a
// different value.
func theResolvedValueShouldHaveChanged(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}
	if !state.hasMemory {
		return errors.New("no value was remembered in this scenario: " +
			"a \"the resolved value is remembered\" step must come first")
	}

	if valuesEqual(state.remembered, result.value) {
		return fmt.Errorf("the resolved value is still %s after the configuration changed. "+
			"The change was signalled but not applied, so the event told the application something untrue",
			describeValue(result.value))
	}
	return nil
}

// metadataTypes are the four types flag metadata can carry.
//
// Object is absent on purpose: openfeature.FlagMetadata is specified to hold a
// boolean, a string, an int64 or a float64, so a structured entry is not
// something a provider can put there and an application read back.
var metadataTypes = []flagType{typeString, typeBoolean, typeInteger, typeFloat}

// theResolvedMetadataShouldContain asserts typed flag-metadata entries on the
// last evaluation; an entry the table does not list is not checked.
//
// The wording and the columns are the specification's own, from
// assets/gherkin/metadata.feature: flag metadata is spec behaviour rather than
// a vendor's, so the question belongs here rather than in each adoption's glue.
func theResolvedMetadataShouldContain(ctx context.Context, table *godog.Table) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	rows, err := dataRows(table, "key", "metadata_type", "value")
	if err != nil {
		return err
	}

	for _, row := range rows {
		key, rawType, rawValue := row[0], row[1], row[2]

		typ, err := metadataType(rawType)
		if err != nil {
			return fmt.Errorf("metadata %q: %w", key, err)
		}
		expected, err := typ.parseValue(rawValue)
		if err != nil {
			return fmt.Errorf("expected metadata %q: %w", key, err)
		}

		actual, err := metadataValue(result.metadata, key, typ)
		if err != nil {
			return err
		}
		if !valuesEqual(expected, actual) {
			return fmt.Errorf("metadata %q (%s) was %s, expected %s. The resolution carried %v",
				key, typ, describeValue(actual), describeValue(expected), result.metadata)
		}
	}
	return nil
}

// theResolvedMetadataIsEmpty asserts that the last evaluation carries no flag
// metadata.
func theResolvedMetadataIsEmpty(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	result, err := state.requireEvaluation()
	if err != nil {
		return err
	}

	if len(result.metadata) > 0 {
		return fmt.Errorf("the resolution carried flag metadata %v, expected none",
			result.metadata)
	}
	return nil
}

// metadataType resolves the type a metadata row declares, rejecting the one
// flag type flag metadata cannot carry.
func metadataType(raw string) (flagType, error) {
	typ, err := parseFlagType(raw)
	if err == nil && slices.Contains(metadataTypes, typ) {
		return typ, nil
	}

	names := make([]string, len(metadataTypes))
	for i, t := range metadataTypes {
		names[i] = string(t)
	}
	return "", fmt.Errorf("unknown metadata type %q: flag metadata is %s",
		raw, strings.Join(names, ", "))
}

// metadataValue reads one flag-metadata entry through the typed accessor the
// row declares.
//
// Through the accessor rather than straight out of the map, because that is the
// question being asked: openfeature.FlagMetadata is a map[string]any, and an
// entry a provider stored as a float64 where the scenario declared an Integer
// is one no application can read back with GetInt.
func metadataValue(metadata openfeature.FlagMetadata, key string, typ flagType) (any, error) {
	var (
		value any
		err   error
	)
	switch typ {
	case typeString:
		value, err = metadata.GetString(key)
	case typeBoolean:
		value, err = metadata.GetBool(key)
	case typeInteger:
		value, err = metadata.GetInt(key)
	case typeFloat:
		value, err = metadata.GetFloat(key)
	default:
		return nil, fmt.Errorf("metadata %q: flag metadata cannot carry a %s", key, typ)
	}

	if err != nil {
		return nil, fmt.Errorf("metadata %q is not readable as %s: %w. The resolution carried %v",
			key, typ, err, metadata)
	}
	return value, nil
}

// theFlagWasModified changes flag configuration on the backend.
func theFlagWasModified(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}

	if err := state.cfg.Control.ChangeFlag(ctx); err != nil {
		return fmt.Errorf("could not change flag configuration on %s: %w",
			state.cfg.Control.Description(), err)
	}
	return nil
}

// dataRows validates a Gherkin table's header and returns its body rows.
func dataRows(table *godog.Table, header ...string) ([][]string, error) {
	if table == nil || len(table.Rows) == 0 {
		return nil, fmt.Errorf("expected a data table with columns %v", header)
	}

	head := table.Rows[0]
	if len(head.Cells) != len(header) {
		return nil, fmt.Errorf("expected a data table with columns %v, got %d columns", header, len(head.Cells))
	}
	for i, want := range header {
		if head.Cells[i].Value != want {
			return nil, fmt.Errorf("expected column %d to be %q, got %q", i+1, want, head.Cells[i].Value)
		}
	}

	rows := make([][]string, 0, len(table.Rows)-1)
	for _, row := range table.Rows[1:] {
		values := make([]string, len(row.Cells))
		for i, cell := range row.Cells {
			values[i] = cell.Value
		}
		rows = append(rows, values)
	}
	return rows, nil
}
