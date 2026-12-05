package testframework

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	flagd "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg"
)

// ValueConverter provides unified type conversion for test steps
type ValueConverter struct{}

// NewValueConverter creates a new value converter
func NewValueConverter() *ValueConverter {
	return &ValueConverter{}
}

// ConvertToReflectValue converts string values to reflect.Value for configuration
func (vc *ValueConverter) ConvertToReflectValue(valueType, value string, fieldType reflect.Type) reflect.Value {
	switch valueType {
	case "Integer":
		intVal, err := strconv.Atoi(value)
		if err != nil {
			panic(fmt.Errorf("failed to convert %s to integer: %w", value, err))
		}
		return reflect.ValueOf(intVal).Convert(fieldType)
	case "Boolean":
		boolVal, err := strconv.ParseBool(value)
		if err != nil {
			panic(fmt.Errorf("failed to convert %s to boolean: %w", value, err))
		}
		return reflect.ValueOf(boolVal).Convert(fieldType)
	case "ResolverType":
		resolverVal := flagd.ResolverType(strings.ToLower(value))
		return reflect.ValueOf(resolverVal).Convert(fieldType)
	case "Long":
		longVal, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			panic(fmt.Errorf("failed to convert %s to long: %w", value, err))
		}
		return reflect.ValueOf(longVal).Convert(fieldType)
	case "StringList":
		splitVal := strings.Split(value, ",")
		for i, v := range splitVal {
			splitVal[i] = strings.TrimSpace(v)
		}
		return reflect.ValueOf(splitVal).Convert(fieldType)
	default:
		return reflect.ValueOf(value).Convert(fieldType)
	}
}

// Utility functions for string formatting and naming

// ToFieldName converts option name to Go field name (capitalize first letter)
func ToFieldName(option string) string {
	r := []rune(option)
	return string(append([]rune{unicode.ToUpper(r[0])}, r[1:]...))
}

// ValueToString converts any value to its string representation
func ValueToString(value interface{}) string {
	return fmt.Sprintf("%v", value)
}

// Helper functions for wrapping state methods
func withStateNoArgs(fn func(*TestState, context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		state := GetStateFromContext(ctx)
		if state == nil {
			return fmt.Errorf("test state not found in context")
		}
		return fn(state, ctx)
	}
}

func withState2Args(fn func(*TestState, context.Context, string, string) error) func(context.Context, string, string) error {
	return func(ctx context.Context, arg1, arg2 string) error {
		state := GetStateFromContext(ctx)
		if state == nil {
			return fmt.Errorf("test state not found in context")
		}
		return fn(state, ctx, arg1, arg2)
	}
}

func withState3Args(fn func(*TestState, context.Context, string, string, string) error) func(context.Context, string, string, string) error {
	return func(ctx context.Context, arg1, arg2, arg3 string) error {
		state := GetStateFromContext(ctx)
		if state == nil {
			return fmt.Errorf("test state not found in context")
		}
		return fn(state, ctx, arg1, arg2, arg3)
	}
}

func withState3ArgsReturningContext(fn func(*TestState, context.Context, string, string, string) (context.Context, error)) func(context.Context, string, string, string) (context.Context, error) {
	return func(ctx context.Context, arg1, arg2, arg3 string) (context.Context, error) {
		state := GetStateFromContext(ctx)
		if state == nil {
			return ctx, fmt.Errorf("test state not found in context")
		}
		return fn(state, ctx, arg1, arg2, arg3)
	}
}

func withStateNoArgsReturningContext(fn func(*TestState, context.Context) (context.Context, error)) func(context.Context) (context.Context, error) {
	return func(ctx context.Context) (context.Context, error) {
		state := GetStateFromContext(ctx)
		if state == nil {
			return ctx, fmt.Errorf("test state not found in context")
		}
		return fn(state, ctx)
	}
}

func GetStateFromContext(ctx context.Context) *TestState {
	if state, ok := ctx.Value(TestStateKey{}).(*TestState); ok {
		return state
	}
	return nil
}
