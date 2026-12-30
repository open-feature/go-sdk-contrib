package tck

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// recordingConfigurationControl records the order in which it is driven, which
// is what the combined provider-and-configuration step exists to fix.
type recordingConfigurationControl struct {
	mu    sync.Mutex
	calls []string
}

var (
	_ BackendControl       = (*recordingConfigurationControl)(nil)
	_ ConfigurationControl = (*recordingConfigurationControl)(nil)
)

func (c *recordingConfigurationControl) record(call string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls = append(c.calls, call)
}

func (c *recordingConfigurationControl) recorded() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.calls...)
}

func (c *recordingConfigurationControl) PrepareScenario(context.Context) error {
	c.record("PrepareScenario")
	return nil
}

func (c *recordingConfigurationControl) ChangeFlag(context.Context) error {
	c.record("ChangeFlag")
	return nil
}

func (c *recordingConfigurationControl) Description() string {
	return "a control that records what it was asked to do"
}

func (c *recordingConfigurationControl) ServeConfiguration(_ context.Context, configuration string) error {
	c.record("ServeConfiguration(" + configuration + ")")
	return nil
}

func TestTheConfigurationIsServedBeforeTheProviderIsCreated(t *testing.T) {
	control := &recordingConfigurationControl{}
	ctx, _ := stepState(t,
		WithName("configuration-order"),
		WithControl(control),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			control.record("NewProvider")
			return memprovider.NewInMemoryProvider(nil), nil
		}),
	)
	t.Cleanup(func() {
		if err := openfeature.SetNamedProvider("tck/configuration-order", openfeature.NoopProvider{}); err != nil {
			t.Logf("could not release the provider: %v", err)
		}
	})

	if _, err := aProviderWithConfiguration(ctx, "stable", "metadata"); err != nil {
		t.Fatalf("a stable provider with \"metadata\" configuration: %v", err)
	}

	// This order is the entire reason the two are one step. Served afterwards,
	// the provider would have connected to the baseline flag set and the
	// scenario would assert against flags it never saw.
	want := []string{"ServeConfiguration(metadata)", "NewProvider"}
	if got := control.recorded(); strings.Join(got, " | ") != strings.Join(want, " | ") {
		t.Errorf("control call order\n got: %s\nwant: %s", strings.Join(got, " | "), strings.Join(want, " | "))
	}
}

func TestAControlOverOneFlagSetRefusesTheConfigurationStep(t *testing.T) {
	ctx, _ := stepState(t, WithName("one-flag-set"), WithControl(untypedControl{}))

	_, err := aProviderWithConfiguration(ctx, "stable", "metadata")
	if err == nil {
		t.Fatal("a control with one flag set accepted a request for a named configuration")
	}
	if !errors.Is(err, ErrUnsupportedControl) {
		t.Errorf("the error is not an unsupported-control error: %v", err)
	}
	// The fix is never "remove a capability" here: no capability gates this
	// operation, and a scenario reaches it by naming a configuration.
	if !strings.Contains(err.Error(), "tck.ConfigurationControl") {
		t.Errorf("the error does not name what to implement: %v", err)
	}
	if strings.Contains(err.Error(), "WithCapabilities") {
		t.Errorf("the error offers a capability fix that does not apply: %v", err)
	}
}

// contextAwareProvider records how the lifecycle steps call it.
type contextAwareProvider struct {
	openfeature.NoopProvider
	mu           sync.Mutex
	initContext  []openfeature.EvaluationContext
	deadlines    int
	shutdownFail error
}

func (p *contextAwareProvider) Init(openfeature.EvaluationContext) error { return nil }
func (p *contextAwareProvider) Shutdown()                                {}

func (p *contextAwareProvider) InitWithContext(ctx context.Context, evalCtx openfeature.EvaluationContext) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.initContext = append(p.initContext, evalCtx)
	if _, ok := ctx.Deadline(); ok {
		p.deadlines++
	}
	return nil
}

func (p *contextAwareProvider) ShutdownWithContext(context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.shutdownFail
}

// The lifecycle steps call a provider the way the SDK does: the context-aware
// methods where it has them, with the scenario's evaluation context.
func TestTheLifecycleStepsUseTheContextAwareMethods(t *testing.T) {
	provider := &contextAwareProvider{shutdownFail: errors.New("the connection would not close")}
	cfg := newConfig([]Option{WithName(t.Name())})
	state := newScenarioState(cfg)
	state.provider = provider
	ctx := withState(context.Background(), state)

	if err := aContextContainingATargetingKey(ctx, "user-1"); err != nil {
		t.Fatal(err)
	}
	if err := theProviderIsInitializedAgain(ctx); err != nil {
		t.Fatal(err)
	}
	if len(provider.initContext) != 1 {
		t.Fatalf("InitWithContext was called %d times, want once", len(provider.initContext))
	}
	if key := provider.initContext[0].TargetingKey(); key != "user-1" {
		t.Errorf("Init got targeting key %q, want the scenario's context", key)
	}
	if provider.deadlines != 1 {
		t.Error("Init got a context without a deadline")
	}

	if err := theProviderIsShutDown(ctx); err != nil {
		t.Fatal(err)
	}
	err := noExceptionShouldHaveBeenThrown(ctx)
	if err == nil || !strings.Contains(err.Error(), "the connection would not close") {
		t.Errorf("the error from ShutdownWithContext is not reported: %v", err)
	}
}
