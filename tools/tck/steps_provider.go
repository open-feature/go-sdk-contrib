package tck

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

// registerProviderSteps binds the steps that put a provider under test, and
// those that address the provider itself rather than a flag: its identity and
// its lifecycle.
func registerProviderSteps(ctx *godog.ScenarioContext) {
	ctx.Step(`^a stable provider$`, aStableProvider)
	ctx.Step(`^an? unavailable provider$`, anUnavailableProvider)
	ctx.Step(`^an? (stable|unavailable) provider with "([^"]*)" configuration$`, aProviderWithConfiguration)
	ctx.Step(`^the provider metadata name should not be empty$`, theProviderMetadataNameShouldNotBeEmpty)
	ctx.Step(`^the provider is shut down$`, theProviderIsShutDown)
	ctx.Step(`^the provider is initialized again$`, theProviderIsInitializedAgain)
	ctx.Step(`^the shutdown should have completed within (\d+)ms$`, theShutdownShouldHaveCompletedWithin)
}

// aStableProvider registers the provider under test against the running,
// seeded backend and waits for it to become ready.
//
// The wait is the point. Every scenario that follows assumes a provider that
// has finished initialising, and a suite that started evaluating before that
// would report races in the TCK as defects in the provider.
func aStableProvider(ctx context.Context) (context.Context, error) {
	state, err := stateFrom(ctx)
	if err != nil {
		return ctx, err
	}

	provider, err := state.cfg.NewProvider(ctx)
	if err != nil {
		return ctx, fmt.Errorf("the provider factory from tck.WithProvider failed: %w", err)
	}
	if provider == nil {
		return ctx, errors.New("the provider factory from tck.WithProvider returned a nil provider")
	}

	panicValue, regErr := registerProvider(ctx, state.cfg.domain(), provider, state.cfg.readyTimeout())
	if panicValue != nil {
		return ctx, fmt.Errorf(
			"the provider panicked while being registered: %v. A provider must never panic out of "+
				"registration — it takes the host application down with it", panicValue)
	}
	if regErr != nil {
		return ctx, fmt.Errorf(
			"the provider did not become ready within %s: %w. The backend is up and seeded at this "+
				"point, so either initialisation is genuinely failing or tck.WithReadyTimeout is too short",
			state.cfg.readyTimeout(), regErr)
	}

	state.provider = provider
	state.providerName = provider.Metadata().Name
	state.client = openfeature.NewClient(state.cfg.domain())
	return ctx, nil
}

// anUnavailableProvider registers a provider pointed at a backend that does not
// exist, without waiting for it.
//
// The scenario asserts the provider settling into an observable error state,
// within a bound the feature file states. That bound measures the provider only
// if the clock starts while it is still initialising, so nothing here waits: an
// error from Init is what the scenario is about and arrives as an event. A panic
// is fatal, because a provider that panics out of registration takes the
// application with it.
func anUnavailableProvider(ctx context.Context) (context.Context, error) {
	state, err := stateFrom(ctx)
	if err != nil {
		return ctx, err
	}

	if state.cfg.NewUnavailableProvider == nil {
		return ctx, fmt.Errorf(
			"no tck.WithUnavailableProvider was given but an @unavailable scenario ran. This is a "+
				"test-configuration bug rather than a provider defect: the suite declared %s "+
				"without supplying a provider that cannot reach its backend. Remove that "+
				"capability, or supply the factory", UnavailableInit)
	}

	provider, err := state.cfg.NewUnavailableProvider(ctx)
	if err != nil {
		return ctx, fmt.Errorf("the factory from tck.WithUnavailableProvider failed: %w", err)
	}
	if provider == nil {
		return ctx, errors.New("the factory from tck.WithUnavailableProvider returned a nil provider")
	}

	// Init goes on after this step returns, so its context is cancelled when
	// the scenario ends rather than here. It has no deadline: an error it
	// produced would be the very event the scenario waits for the provider to
	// report.
	initCtx, cancel := context.WithCancel(ctx)
	state.release = append(state.release, cancel)

	panicValue, regErr := startProvider(initCtx, state.cfg.domain(), provider)
	if panicValue != nil {
		return ctx, fmt.Errorf(
			"the provider panicked while being registered against an unreachable backend: %v. "+
				"Failing to connect must be reported as an error state, never as a panic", panicValue)
	}
	if regErr != nil {
		return ctx, fmt.Errorf("the provider could not be registered: %w", regErr)
	}

	state.provider = provider
	state.client = openfeature.NewClient(state.cfg.domain())
	return ctx, nil
}

// aProviderWithConfiguration puts a provider under test against one of the
// backend's own named flag configurations.
//
// One step rather than two, because the order was the whole difficulty: the
// backend has to be serving that configuration before the provider connects to
// it, and a scenario that said so in a separate Given could put it after "a
// stable provider" and watch the provider connect to the wrong flags. Here it
// cannot.
//
// The name is the backend's own — see ConfigurationControl — so this is for
// extension scenarios. A canonical scenario names no configuration: the
// baseline every control serves is what it is written against.
func aProviderWithConfiguration(ctx context.Context, flavour, configuration string) (context.Context, error) {
	state, err := stateFrom(ctx)
	if err != nil {
		return ctx, err
	}

	control, err := configurationControl(state.cfg.Control)
	if err != nil {
		return ctx, err
	}
	if err := control.ServeConfiguration(ctx, configuration); err != nil {
		return ctx, fmt.Errorf("could not make %s serve the %q configuration: %w",
			state.cfg.Control.Description(), configuration, err)
	}

	switch flavour {
	case "stable":
		return aStableProvider(ctx)
	case "unavailable":
		return anUnavailableProvider(ctx)
	default:
		return ctx, fmt.Errorf("unknown provider flavour %q: the TCK recognises stable and unavailable",
			flavour)
	}
}

// theProviderMetadataNameShouldNotBeEmpty asserts that the provider identifies
// itself (requirement 2.1.1).
//
// Too small to test, until a conformance report keyed on this name made an
// empty one into a report nobody can attribute.
func theProviderMetadataNameShouldNotBeEmpty(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	provider, err := state.requireProvider()
	if err != nil {
		return err
	}

	if provider.Metadata().Name == "" {
		return errors.New("the provider's metadata name is empty. A provider must identify itself; " +
			"an empty name leaves every report and log line about it unattributable")
	}
	return nil
}

// theProviderIsShutDown calls the provider's own Shutdown, directly —
// ShutdownWithContext where it has one, as the SDK does.
//
// Directly, and not by replacing it in the SDK: replacing a provider tests the
// SDK's bookkeeping as much as the provider's shutdown, and Appendix B already
// covers the SDK. It also leaves the provider registered, so that a following
// "the provider is initialized again" step brings the very same instance back
// and the client still reaches it.
//
// A provider that does not implement openfeature.StateHandler has no shutdown
// to call, and the step records an instantaneous no-op; the @lifecycle gate
// normally keeps such a provider out of these scenarios.
func theProviderIsShutDown(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	provider, err := state.requireProvider()
	if err != nil {
		return err
	}

	handler, ok := provider.(openfeature.StateHandler)
	if !ok {
		state.lifecycle = append(state.lifecycle, lifecycleCall{operation: lifecycleShutdown})
		return nil
	}

	timeout := state.cfg.readyTimeout()
	call, err := callStateHandler(lifecycleShutdown, timeout, func() error {
		aware, ok := provider.(openfeature.ContextAwareStateHandler)
		if !ok {
			handler.Shutdown()
			return nil
		}
		bounded, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return aware.ShutdownWithContext(bounded)
	})
	if err != nil {
		return err
	}
	state.lifecycle = append(state.lifecycle, call)
	return nil
}

// theProviderIsInitializedAgain calls the provider's own Init, directly, on the
// instance the scenario shut down, with the scenario's evaluation context —
// InitWithContext where it has one, as the SDK does.
//
// The same instance is the point: requirement 2.5.2's only observable proof is
// that a shut-down provider can be initialised again and then serves flags.
// The client still routes to this instance because it was never replaced in
// the SDK, and the SDK still holds it as READY because it was never told about
// the shutdown; both are what let the following evaluation reach the provider.
//
// Registering it with the SDK again would not do. The SDK compares providers
// with reflect.DeepEqual unless they are pointers, so it can conclude that the
// provider has not changed and initialise nothing — and even where it does
// re-initialise, the outcome would be the SDK's rather than the provider's.
func theProviderIsInitializedAgain(ctx context.Context) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	provider, err := state.requireProvider()
	if err != nil {
		return err
	}

	handler, ok := provider.(openfeature.StateHandler)
	if !ok {
		state.lifecycle = append(state.lifecycle, lifecycleCall{operation: lifecycleInit})
		return nil
	}

	timeout := state.cfg.readyTimeout()
	evalCtx := state.evalContext
	call, err := callStateHandler(lifecycleInit, timeout, func() error {
		aware, ok := provider.(openfeature.ContextAwareStateHandler)
		if !ok {
			return handler.Init(evalCtx)
		}
		bounded, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return aware.InitWithContext(bounded, evalCtx)
	})
	if err != nil {
		return err
	}
	state.lifecycle = append(state.lifecycle, call)
	return nil
}

// theShutdownShouldHaveCompletedWithin bounds the most recent shutdown.
//
// What is being asserted is that shutdown returns at all rather than waiting on
// a backend that will never answer; the bound the feature file gives is
// generous.
func theShutdownShouldHaveCompletedWithin(ctx context.Context, millis int) error {
	state, err := stateFrom(ctx)
	if err != nil {
		return err
	}
	call, err := state.lastShutdown()
	if err != nil {
		return err
	}

	bound := time.Duration(millis) * time.Millisecond
	if call.duration > bound {
		return fmt.Errorf("shutdown took %s, over the %s bound. A shutdown that waits for a graceful "+
			"close of a connection that will never answer hangs the host application's own shutdown",
			call.duration, bound)
	}
	return nil
}

// callStateHandler runs one openfeature.StateHandler method on its own
// goroutine, timing it and converting a panic into a value the assertions can
// report rather than letting it unwind through godog.
//
// Its own goroutine, so that the wait can be bounded. A shutdown that never
// returns is the very defect the prompt-shutdown scenario exists to catch, and
// calling it inline would hang the test binary until go test killed it, with
// no scenario named; giving up after timeout fails the step instead. The
// goroutine is abandoned in that case, which is the price of not hanging.
func callStateHandler(operation string, timeout time.Duration, fn func() error) (lifecycleCall, error) {
	done := make(chan lifecycleCall, 1)
	started := time.Now()

	go func() {
		call := lifecycleCall{operation: operation}
		defer func() {
			call.duration = time.Since(started)
			if v := recover(); v != nil {
				call.panicked = true
				call.panicValue = v
			}
			done <- call
		}()
		call.err = fn()
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case call := <-done:
		return call, nil
	case <-timer.C:
		return lifecycleCall{}, fmt.Errorf(
			"the provider's %s did not return within %s. A %s that blocks on its backend hangs the "+
				"host application; if the provider is merely slow, raise tck.WithReadyTimeout",
			operation, timeout, operation)
	}
}

// startProvider hands a provider to the OpenFeature API without waiting for its
// initialisation, converting a panic as registerProvider does.
func startProvider(
	ctx context.Context,
	domain string,
	provider openfeature.FeatureProvider,
) (panicValue any, regErr error) {
	defer func() {
		if v := recover(); v != nil {
			panicValue = v
		}
	}()

	return nil, openfeature.SetNamedProviderWithContext(ctx, domain, provider)
}

// registerProvider hands a provider to the OpenFeature API and waits for
// initialisation to settle, converting a panic into a value the caller can
// report rather than letting it unwind through godog.
func registerProvider(
	ctx context.Context,
	domain string,
	provider openfeature.FeatureProvider,
	timeout time.Duration,
) (panicValue any, regErr error) {
	defer func() {
		if v := recover(); v != nil {
			panicValue = v
		}
	}()

	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	regErr = openfeature.SetNamedProviderWithContextAndWait(tctx, domain, provider)
	return nil, regErr
}
