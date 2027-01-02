package tck

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/open-feature/go-sdk/openfeature"
)

// slowUnreachableProvider takes its time to give up on a backend that is not
// there.
type slowUnreachableProvider struct {
	openfeature.NoopProvider
	delay time.Duration
}

func (p *slowUnreachableProvider) Init(openfeature.EvaluationContext) error {
	time.Sleep(p.delay)
	return errors.New("the backend is unreachable")
}

func (p *slowUnreachableProvider) Shutdown() {}

// emittingProvider reports whatever status its test sends it.
type emittingProvider struct {
	openfeature.NoopProvider
	events chan openfeature.Event
}

func (p *emittingProvider) Metadata() openfeature.Metadata {
	return openfeature.Metadata{Name: "emitting"}
}

func (p *emittingProvider) EventChannel() <-chan openfeature.Event { return p.events }

func (p *emittingProvider) emit(eventType openfeature.EventType) {
	p.events <- openfeature.Event{ProviderName: "emitting", EventType: eventType}
}

// stepContext is a scenario with the given configuration, torn down with the
// test.
func stepContext(t *testing.T, opts ...Option) context.Context {
	t.Helper()

	cfg := newConfig(append([]Option{WithName(t.Name())}, opts...))
	state := newScenarioState(cfg)
	t.Cleanup(func() {
		if err := state.teardown(); err != nil {
			t.Error(err)
		}
	})
	return withState(context.Background(), state)
}

// The bound a feature file puts on an unavailable provider's error event must
// measure the provider, so registering it cannot wait for it first.
func TestAnUnavailableProviderIsNotWaitedFor(t *testing.T) {
	const delay = time.Second
	ctx := stepContext(t,
		WithReadyTimeout(10*time.Second),
		WithUnavailableProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			return &slowUnreachableProvider{delay: delay}, nil
		}))

	started := time.Now()
	ctx, err := anUnavailableProvider(ctx)
	if err != nil {
		t.Fatalf("registering: %v", err)
	}
	if took := time.Since(started); took >= delay/2 {
		t.Fatalf("registering took %s; it waited for a provider that needs %s to give up", took, delay)
	}

	if err := aEventHandler(ctx, "error"); err != nil {
		t.Fatalf("adding the handler: %v", err)
	}
	if err := theEventHandlerShouldHaveBeenExecutedWithin(ctx, "error", 100); err == nil {
		t.Fatal("an error event within 100ms from a provider that needs a second to give up")
	}
	if err := theEventHandlerShouldHaveBeenExecutedWithin(ctx, "error", 5000); err != nil {
		t.Fatalf("the error event: %v", err)
	}
	if err := theClientShouldBeInState(ctx, "error"); err != nil {
		t.Fatal(err)
	}
}

// A status that arrives a moment after the step asks for it still satisfies it.
func TestTheClientStateIsAwaited(t *testing.T) {
	provider := &emittingProvider{events: make(chan openfeature.Event, 1)}
	ctx := stepContext(t,
		WithReadyTimeout(5*time.Second),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) { return provider, nil }))

	ctx, err := aStableProvider(ctx)
	if err != nil {
		t.Fatalf("registering: %v", err)
	}
	provider.emit(openfeature.ProviderStale)
	if err := theClientShouldBeInState(ctx, "stale"); err != nil {
		t.Fatal(err)
	}

	go func() {
		time.Sleep(200 * time.Millisecond)
		provider.emit(openfeature.ProviderReady)
	}()
	if err := theClientShouldBeInState(ctx, "ready"); err != nil {
		t.Fatalf("the provider became ready 200ms later, within the ready timeout: %v", err)
	}
}

func TestAClientStateThatNeverComesFails(t *testing.T) {
	ctx := stepContext(t,
		WithReadyTimeout(100*time.Millisecond),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			return openfeature.NoopProvider{}, nil
		}))

	ctx, err := aStableProvider(ctx)
	if err != nil {
		t.Fatalf("registering: %v", err)
	}
	if err := theClientShouldBeInState(ctx, "fatal"); err == nil {
		t.Fatal("a ready provider satisfied a fatal state")
	}
}

// Appendix F: the provider is replaced at the end of its scenario, so that its
// shutdown is started there and not by the next scenario's registration.
func TestTheProviderIsReplacedAtTheEndOfItsScenario(t *testing.T) {
	cfg := newConfig([]Option{
		WithName(t.Name()),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			return &emittingProvider{events: make(chan openfeature.Event)}, nil
		}),
	})
	ctx, err := aStableProvider(withState(context.Background(), newScenarioState(cfg)))
	if err != nil {
		t.Fatalf("registering: %v", err)
	}

	r := &runner{cfg: *cfg, t: t}
	if _, err := r.afterScenario(ctx, scenarioWithTags("any"), nil); err != nil {
		t.Fatal(err)
	}

	if name := openfeature.NamedProviderMetadata(cfg.domain()).Name; name != (openfeature.NoopProvider{}).Metadata().Name {
		t.Errorf("after its scenario the domain still holds %q, want the no-op provider", name)
	}
}

// patientProvider gives up only when its context ends.
type patientProvider struct{ openfeature.NoopProvider }

func (patientProvider) Init(openfeature.EvaluationContext) error { return nil }
func (patientProvider) Shutdown()                                {}

func (patientProvider) InitWithContext(ctx context.Context, _ openfeature.EvaluationContext) error {
	<-ctx.Done()
	return ctx.Err()
}

func (patientProvider) ShutdownWithContext(context.Context) error { return nil }

// The error an @unavailable scenario waits for has to be the provider's own. A
// deadline on the context given to Init would produce one by itself, for a
// provider that never notices its backend is gone.
func TestAnUnavailableProvidersInitHasNoDeadline(t *testing.T) {
	ctx := stepContext(t,
		WithReadyTimeout(200*time.Millisecond),
		WithUnavailableProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			return patientProvider{}, nil
		}))

	ctx, err := anUnavailableProvider(ctx)
	if err != nil {
		t.Fatalf("registering: %v", err)
	}
	if err := aEventHandler(ctx, "error"); err != nil {
		t.Fatalf("adding the handler: %v", err)
	}
	if err := theEventHandlerShouldHaveBeenExecutedWithin(ctx, "error", 1000); err == nil {
		t.Fatal("an error event from a provider that never gave up: the suite ended its Init for it")
	}
}
