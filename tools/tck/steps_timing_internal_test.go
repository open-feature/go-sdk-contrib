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
		state.teardown()
		if err := openfeature.SetNamedProvider(cfg.domain(), openfeature.NoopProvider{}); err != nil {
			t.Errorf("releasing the provider: %v", err)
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
