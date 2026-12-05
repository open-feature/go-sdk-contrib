package testframework

import (
	flagd "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg"
)

// TestStateKey is the key used to pass TestState across context.Context
type TestStateKey struct{}

// TestState holds the state the configuration steps share within a scenario
type TestState struct {
	// EnvVars records the original value of every environment variable a
	// scenario set, so CleanupEnvironmentVariables can restore it.
	EnvVars map[string]string

	ProviderOptions []ProviderOption
	ProviderConfig  ErrorAwareProviderConfiguration
}

// ProviderOption is a struct to store the defined options between steps
type ProviderOption struct {
	Option    string
	ValueType string
	Value     string
}

// ErrorAwareProviderConfiguration contains a ProviderConfiguration and an error
type ErrorAwareProviderConfiguration struct {
	Configuration *flagd.ProviderConfiguration
	Error         error
}
