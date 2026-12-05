package conformance

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/cucumber/godog"
	flagd "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg"
	"github.com/open-feature/go-sdk-contrib/tests/flagd/v3/testframework"
	"github.com/open-feature/go-sdk-contrib/tools/tck"
)

// Steps for flagd-testbed's tck-extensions scenarios that are about flagd
// rather than about providers in general. A scenario records provider options
// in its step context, and the TCK's own "a stable provider" step hands that
// context to the provider factory, which applies them.

type scenarioOptionsKey struct{}

// scenarioOptions is what a scenario asked of the next provider it creates.
type scenarioOptions struct {
	options []flagd.ProviderOption

	// Resolved against the stack by the factory, which has the endpoint.
	targetURI string
	forbidden bool
}

func optionsFrom(ctx context.Context) scenarioOptions {
	if o, ok := ctx.Value(scenarioOptionsKey{}).(scenarioOptions); ok {
		return o
	}
	return scenarioOptions{}
}

// extensionSteps carries what the steps need from the suite: the directory
// the testbed assets were written to, and the running stack's endpoint.
type extensionSteps struct {
	testbedDir string

	// The endpoint is for the unavailable-provider factory, which the TCK does
	// not give one. Every stable provider records it, and canonical scenarios
	// build several before any extension scenario runs.
	mu       sync.Mutex
	endpoint *tck.BackendEndpoint
}

func (s *extensionSteps) register(ctx *godog.ScenarioContext) {
	ctx.Step(`^an option "([^"]*)" of type "([^"]*)" with value "([^"]*)"$`, s.anOption)
	ctx.Step(`^a target URI "([^"]*)" routed through envoy$`, aTargetURIRoutedThroughEnvoy)
	ctx.Step(`^the provider connects to envoy's forbidden listener$`, theProviderConnectsToTheForbiddenListener)
}

// anOption sets a ProviderConfiguration field by the testbed's option name.
func (s *extensionSteps) anOption(ctx context.Context, option, valueType, value string) (context.Context, error) {
	if option == "certPath" {
		// Named relative to the testbed root.
		value = filepath.Join(s.testbedDir, filepath.FromSlash(value))
	}

	field := testframework.ToFieldName(option)
	if _, ok := reflect.TypeOf(flagd.ProviderConfiguration{}).FieldByName(field); !ok {
		return ctx, fmt.Errorf("flagd.ProviderConfiguration has no field %q for option %q", field, option)
	}

	converter := testframework.NewValueConverter()
	set := func(p *flagd.ProviderConfiguration) {
		target := reflect.ValueOf(p).Elem().FieldByName(field)
		target.Set(converter.ConvertToReflectValue(valueType, value, target.Type()))
	}

	o := optionsFrom(ctx)
	o.options = append(append([]flagd.ProviderOption{}, o.options...), set)
	return context.WithValue(ctx, scenarioOptionsKey{}, o), nil
}

func aTargetURIRoutedThroughEnvoy(ctx context.Context, targetURI string) (context.Context, error) {
	o := optionsFrom(ctx)
	o.targetURI = targetURI
	return context.WithValue(ctx, scenarioOptionsKey{}, o), nil
}

func theProviderConnectsToTheForbiddenListener(ctx context.Context) (context.Context, error) {
	o := optionsFrom(ctx)
	o.forbidden = true
	return context.WithValue(ctx, scenarioOptionsKey{}, o), nil
}

func (s *extensionSteps) recordEndpoint(endpoint tck.BackendEndpoint) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.endpoint = &endpoint
}

func (s *extensionSteps) recordedEndpoint() (tck.BackendEndpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.endpoint == nil {
		return tck.BackendEndpoint{}, errors.New("no stable provider has run yet, so the stack's endpoint is unknown")
	}
	return *s.endpoint, nil
}

// scenarioProviderOptions resolves what the scenario recorded against the
// stack. A target URI or the forbidden listener replaces host and port; the
// port of a target-URI provider stays closed so it cannot fall back to them.
func scenarioProviderOptions(o scenarioOptions, endpoint tck.BackendEndpoint) ([]flagd.ProviderOption, error) {
	options := o.options

	if o.targetURI != "" || o.forbidden {
		host, err := endpoint.ServiceHost(envoyService)
		if err != nil {
			return nil, err
		}

		if o.forbidden {
			port, err := endpoint.ServicePort(envoyService, envoyForbiddenPort)
			if err != nil {
				return nil, err
			}
			options = append(options, flagd.WithHost(host), flagd.WithPort(uint16(port)))
		}

		if o.targetURI != "" {
			port, err := endpoint.ServicePort(envoyService, envoyRoutingPort)
			if err != nil {
				return nil, err
			}
			uri := strings.Replace(o.targetURI, "localhost", host, 1)
			uri = strings.Replace(uri, "<port>", strconv.Itoa(port), 1)
			options = append(options, flagd.WithTargetUri(uri), flagd.WithPort(unavailablePort))
		}
	}

	return options, nil
}
