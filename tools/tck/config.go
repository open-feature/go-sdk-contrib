package tck

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

// Default timings. Both are deliberately generous: a suite that reports a
// timeout when the provider was merely slow costs far more to diagnose than a
// suite that takes a few extra seconds to fail.
const (
	defaultEventTimeout = 12 * time.Second
	defaultReadyTimeout = 30 * time.Second
)

// ProviderFactory creates a provider under test.
//
// It is a factory rather than a single instance because each scenario gets its
// own provider, and because a provider often cannot be configured before the
// suite starts — a container stack's host ports do not exist until it is up.
type ProviderFactory func(ctx context.Context) (openfeature.FeatureProvider, error)

// EndpointProviderFactory creates a provider under test against the running
// Compose stack.
//
// The endpoint carries the dynamically mapped host ports, which do not exist
// until the stack has started. See WithProviderFromEndpoint.
type EndpointProviderFactory func(ctx context.Context, endpoint BackendEndpoint) (openfeature.FeatureProvider, error)

// config is the accumulated result of the options passed to Run.
//
// Every field is reachable through exactly one Option, so the set of things an
// adopter can say is the set of With* functions in this package.
type config struct {
	// Name identifies the suite in test output. Set by WithName. Required.
	Name string

	// NewProvider creates the provider under test. Set by WithProvider.
	//
	// Exactly one of NewProvider and NewProviderFromEndpoint is set; Run
	// derives the first from the second when the Compose harness owns the
	// stack.
	NewProvider ProviderFactory

	// NewProviderFromEndpoint creates the provider under test from the running
	// Compose stack's endpoint. Set by WithProviderFromEndpoint.
	NewProviderFromEndpoint EndpointProviderFactory

	// Control is the seam through which the TCK manipulates the backend. Set by
	// WithControl, or built by the Compose harness against the control API.
	Control BackendControl

	// NewUnavailableProvider creates a provider pointed at a backend that does
	// not exist. Set by WithUnavailableProvider.
	NewUnavailableProvider ProviderFactory

	// Capabilities is the optional parts of the provider contract this provider
	// claims. Set by WithCapabilities.
	Capabilities []Capability

	// IncludeTags narrows the adopter's own extension scenarios to those
	// carrying one of these Gherkin tags. Set by WithIncludeTags.
	IncludeTags []string

	// ExcludeTags skips the adopter's own extension scenarios carrying any of
	// these Gherkin tags. Set by WithExcludeTags.
	ExcludeTags []string

	// KnownDeviations records gaps the provider is known to have against parts
	// of the specification that are not optional. Set by WithKnownDeviations.
	KnownDeviations []KnownDeviation

	// EventTimeout is how long to wait for a provider event to arrive. Set by
	// WithEventTimeout.
	EventTimeout time.Duration

	// ReadyTimeout is how long to wait for a provider to reach READY. Set by
	// WithReadyTimeout.
	ReadyTimeout time.Duration

	// ExtensionFeatures supplies feature files of the adopter's own. Set by
	// WithFeatures.
	ExtensionFeatures fs.FS

	// ExtensionSteps registers step definitions of the adopter's own. Set by
	// WithSteps.
	ExtensionSteps func(*godog.ScenarioContext)

	// compose describes the Docker Compose stack the suite owns, or is nil when
	// the adopter supplies its own Control. Set by the compose options.
	compose *composeConfig
}

// Option configures a Run.
type Option func(*config)

// WithName identifies the suite in test output. Required.
//
// It also scopes the OpenFeature domain the TCK registers providers under, so
// two suites in the same test binary do not observe each other's providers.
//
// Use something that reads well in a failure message: "flagd-rpc",
// "in-memory", "go-feature-flag".
func WithName(name string) Option {
	return func(c *config) { c.Name = name }
}

// WithProvider supplies the factory that creates the provider under test,
// configured against a backend that is already running and seeded with the
// canonical flag set. Called once per scenario.
//
// Return a configured but uninitialised provider. The TCK owns the lifecycle
// from there: it registers each provider with the OpenFeature API under a
// suite-scoped domain, waits for it to become ready, and replaces it at the end
// of its scenario so it is shut down. Do not call openfeature.SetProvider or
// initialise the provider yourself.
//
// Required, unless the suite owns the stack — see WithProviderFromEndpoint,
// which is the same factory with the discovered endpoint handed to it.
func WithProvider(factory ProviderFactory) Option {
	return func(c *config) { c.NewProvider = factory }
}

// WithControl supplies the seam through which the TCK manipulates the backend.
//
// See BackendControl for which implementation is right for your provider: a
// provider with a real backend drives it over the HTTP control API; a provider
// with no backend at all may control it in-process.
//
// Required, unless the suite owns the stack: with WithComposeFile the TCK
// builds an HTTPControl against the stack's control API itself, and passing
// both is refused rather than silently preferring one.
func WithControl(control BackendControl) Option {
	return func(c *config) { c.Control = control }
}

// WithUnavailableProvider supplies a factory creating a provider pointed at a
// backend that does not exist.
//
// Used by the initialisation-failure scenarios, which assert that a provider
// unable to reach its backend settles into ERROR and emits PROVIDER_ERROR
// rather than hanging or panicking out of registration.
//
// Point it at a closed port on localhost. Do not point it at the backend under
// test — that must stay up and reachable, and simulated outages belong to the
// control. Configure a short connection deadline: the scenario allows a bounded
// time for the error event, and a provider with a 30-second connect timeout will
// not make it.
//
// Required only when WithCapabilities includes UnavailableInit; leaving both out
// skips those scenarios with the reason reported.
func WithUnavailableProvider(factory ProviderFactory) Option {
	return func(c *config) { c.NewUnavailableProvider = factory }
}

// WithCapabilities claims the optional parts of the provider contract this
// provider supports. Each claim is a statement the run tests: one failing
// scenario of a claimed capability fails the run. A scenario tagged with a
// capability that is not claimed is skipped and reported as not claimed, never
// as passed.
//
// Nothing is claimed by default, so without this option only the basics run.
// Claim a capability when the provider supports all of it, and list each claim
// out; decide by running the suite, not by reading the provider's source.
//
// A reserved capability (see Capability.IsReserved) and one the Go SDK cannot
// express (see Capability.IsInexpressible) are both rejected here, as
// configuration mistakes rather than conformance results. The error says which
// is which, because they mean different things.
func WithCapabilities(capabilities ...Capability) Option {
	return func(c *config) { c.Capabilities = capabilities }
}

// WithIncludeTags narrows this suite to the extension scenarios carrying at
// least one of the named Gherkin tags.
//
// It is a filter and not a hint: once anything is named here, an extension
// scenario carrying none of those tags is skipped, and that includes a scenario
// carrying no tag at all. The other reading — an untagged scenario belonging to
// every suite — would run a mode-specific scenario in the wrong mode the first
// time someone forgot a tag, and report the pass as conformance.
//
// This is how one directory of extension features serves two suites that cannot
// both run all of it: a provider with an RPC mode and an in-process mode points
// both at the same filesystem, and each suite includes its own tag.
//
//	tck.WithIncludeTags("@rpc")
//
// Naming nothing — the default — selects every extension scenario.
//
// Only an adopter's own tags can be named. A capability tag is refused as a
// configuration error, so this selection can never skip what WithCapabilities
// already gates, and the canonical scenarios are exempt from it altogether:
// Appendix F's scenarios are the conformance result, and an adoption that could
// filter them would publish a narrower run under the same name.
//
// A later WithIncludeTags replaces an earlier one rather than adding to it, as
// every option here does. Optional.
func WithIncludeTags(tags ...string) Option {
	return func(c *config) { c.IncludeTags = tags }
}

// WithExcludeTags skips the extension scenarios carrying any of the named
// Gherkin tags.
//
// It is the half of the selection that wins: a scenario carrying an excluded
// tag is skipped even when it carries an included one too, so an exclusion a
// suite made deliberately is not undone by widening the include set.
//
//	tck.WithExcludeTags("@fractional-v1")
//
// Use it for an extension scenario this suite is known not to be able to run —
// a targeting dialect the backend predates, a scenario parked while a defect is
// open, a feature whose steps the suite does not define. Excluded scenarios are
// not run at all, and the own tests list each one as skipped with its tag, which
// is what makes the omission visible next to the result rather than inferrable
// from a scenario count.
//
// The same two restrictions as WithIncludeTags apply: a capability tag is a
// configuration error, and the canonical scenarios are exempt. Naming one tag
// as both included and excluded is refused as well.
//
// A later WithExcludeTags replaces an earlier one. Optional.
func WithExcludeTags(tags ...string) Option {
	return func(c *config) { c.ExcludeTags = tags }
}

// WithKnownDeviations records defects the provider is known to have: ones that
// keep a capability unclaimed, or that make a basic scenario fail.
//
// Not claiming a capability says its scenarios were not run, but not why, and a
// design choice and a defect are the same skip with the same reason. This is
// where the author says which. It never changes a result.
//
// Empty by default, which is silence rather than a claim. See KnownDeviation,
// TrackedDeviation and UntrackedDeviation for what belongs here.
func WithKnownDeviations(deviations ...KnownDeviation) Option {
	return func(c *config) { c.KnownDeviations = deviations }
}

// WithEventTimeout sets how long to wait for a provider event to arrive.
//
// Providers observe backend changes on wildly different timescales: a streaming
// provider sees a configuration change in milliseconds, one that polls every 30
// seconds may need most of a poll interval to notice. Set it to comfortably
// exceed your worst-case detection latency, or the suite reports timeouts that
// are really just impatience.
//
// Individual scenarios can tighten this with the explicit "within {int}ms"
// step, which always wins over this value.
//
// Defaults to 12 seconds.
func WithEventTimeout(timeout time.Duration) Option {
	return func(c *config) { c.EventTimeout = timeout }
}

// WithReadyTimeout sets how long to wait for a provider to reach READY during
// initialisation.
//
// It also bounds how long "the client should be in <state> state" waits, and
// each direct Shutdown and Init the lifecycle scenarios make on the provider, so
// that one which never returns fails its step rather than hanging the test
// binary.
//
// Defaults to 30 seconds.
func WithReadyTimeout(timeout time.Duration) Option {
	return func(c *config) { c.ReadyTimeout = timeout }
}

// WithFeatures supplies feature files of your own, to run in the same suite as
// the canonical ones and under the same backend lifecycle.
//
// This is for behaviour the specification does not describe and cannot, where
// the scenarios still need a provider registered per scenario, a backend reset
// between them, and the event plumbing the TCK already owns.
//
// Any .feature file anywhere in the filesystem is picked up, so a directory is
// the usual thing to pass:
//
//	tck.WithFeatures(os.DirFS("testdata/tck-extensions"))
//
// The files appear to the run under an "extensions/" prefix, and the canonical
// assets keep their "gherkin/" one. Nothing you supply is reachable under the
// canonical prefix, so an extension file named evaluation.feature is an
// addition and never a replacement. The same partition distinguishes the two in
// a conformance report: a result whose feature URI starts with "gherkin/" is
// canonical, one under "extensions/" is yours.
//
// A filesystem holding no .feature file is refused rather than quietly running
// the canonical suite alone, that being how mis-wired extensions otherwise go
// unnoticed.
//
// Optional.
func WithFeatures(features fs.FS) Option {
	return func(c *config) { c.ExtensionFeatures = features }
}

// WithSteps registers step definitions of your own, for your extension
// scenarios only (see WithFeatures). Neither your steps nor your hooks reach a
// canonical scenario, so without WithFeatures it has no effect.
//
// It is called for each extension scenario after the TCK's own steps, so your
// definitions see the same scenario context and can use the same godog hooks.
// Steps whose expressions collide with the TCK's are ambiguous to godog and
// fail the scenario, so keep the wording distinct.
//
//	tck.WithSteps(func(ctx *godog.ScenarioContext) {
//	    ctx.Step(`^the fractional bucket for "([^"]*)" is "([^"]*)"$`, theBucketIs)
//	})
//
// Your steps run inside the TCK's scenario lifecycle: the provider is already
// registered and ready, and the control's PrepareScenario has already reset the
// backend. Reach the provider under test with ClientFromContext rather than
// building a client of your own. Optional.
func WithSteps(register func(*godog.ScenarioContext)) Option {
	return func(c *config) { c.ExtensionSteps = register }
}

// newConfig applies the options in order, so a later option wins over an
// earlier one and an adoption can layer a shared base on top of a per-suite
// difference.
func newConfig(opts []Option) *config {
	c := &config{}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(c)
	}
	return c
}

// validate reports whether the configuration can run a suite at all, naming
// what is missing rather than failing later inside a step.
func (c *config) validate() error {
	var problems []error

	if c.Name == "" {
		problems = append(problems, errors.New("tck.WithName is required: it scopes the OpenFeature domain and identifies the suite in test output"))
	}

	problems = append(problems, c.validateProviderSource()...)

	// With feature files the own tests register the steps; without one nothing
	// would, and a definition that cannot be registered would pass unseen.
	if c.ExtensionSteps != nil && c.ExtensionFeatures == nil {
		if err := checkStepDefinitions(c.ExtensionSteps); err != nil {
			problems = append(problems, err)
		}
	}

	if err := validateAdopterTags(c.IncludeTags, c.ExcludeTags); err != nil {
		problems = append(problems, err)
	}

	caps, err := newCapabilitySet(c.Capabilities)
	if err != nil {
		problems = append(problems, err)
		return errors.Join(problems...)
	}
	if err := checkClaimsAreTestable(caps); err != nil {
		problems = append(problems, err)
	}
	if err := validateDeviations(c.KnownDeviations, caps); err != nil {
		problems = append(problems, err)
	}
	if caps.has(UnavailableInit) && c.NewUnavailableProvider == nil {
		problems = append(problems, errors.New(
			"tck.WithCapabilities claims tck.UnavailableInit but no tck.WithUnavailableProvider was given: "+
				"the @unavailable scenarios need a provider pointed at a backend that does not exist. "+
				"Supply one, or remove the claim so those scenarios are skipped as not claimed"))
	}

	return errors.Join(problems...)
}

// validateProviderSource checks the one place this configuration can be
// ambiguous: which of the two adoption paths the suite is on.
//
// The Compose path and the manual path each supply a provider factory and a
// control, and mixing them means one of the two is silently ignored — a
// provider pointed at a stack whose control the suite is not driving, or a
// control driving a stack no provider is pointed at. Both produce failures that
// look like provider defects, so the combination is refused here instead.
func (c *config) validateProviderSource() []error {
	var problems []error

	switch {
	case c.NewProvider != nil && c.NewProviderFromEndpoint != nil:
		problems = append(problems, errors.New(
			"tck.WithProvider and tck.WithProviderFromEndpoint are both set: the first builds a "+
				"provider against a backend you started, the second against the Compose stack the "+
				"suite starts. Pick the one that matches how the backend is run"))
	case c.NewProvider == nil && c.NewProviderFromEndpoint == nil:
		problems = append(problems, errors.New(
			"tck.WithProvider is required: the TCK has nothing to test without it. With a Compose "+
				"stack, use tck.WithProviderFromEndpoint, which receives the stack's discovered host ports"))
	}

	if c.compose == nil {
		if c.Control == nil {
			problems = append(problems, errors.New(
				"tck.WithControl is required: see tck.BackendControl for which implementation fits "+
					"your provider. With a Compose stack the suite builds one for you — use "+
					"tck.WithComposeFile and the TCK drives the stack's control API itself"))
		}
		if c.NewProviderFromEndpoint != nil {
			problems = append(problems, errors.New(
				"tck.WithProviderFromEndpoint was given without tck.WithComposeFile: there is no "+
					"stack for the endpoint to describe. Add tck.WithComposeFile, or build the "+
					"provider with tck.WithProvider"))
		}
		return problems
	}

	if c.Control != nil {
		problems = append(problems, errors.New(
			"tck.WithControl and tck.WithComposeFile are both set: the Compose harness builds an "+
				"HTTPControl against the stack's own control API, so a second control would drive a "+
				"backend the suite is not running. Remove one"))
	}
	if c.NewProvider != nil {
		problems = append(problems, errors.New(
			"tck.WithProvider was given with tck.WithComposeFile: the stack's host ports are assigned "+
				"when it starts, so a factory that cannot see them cannot reach it. Use "+
				"tck.WithProviderFromEndpoint"))
	}
	problems = append(problems, c.compose.validate()...)

	return problems
}

// validateAdopterTags checks the include and exclude selection once, at suite
// start, rather than only as each scenario reaches the gate.
//
// A misconfiguration here is invisible at scenario time: a tag that matches
// nothing and a tag meant to match nothing produce the same run, and an include
// set holding only a malformed tag skips every extension scenario while
// reporting each skip as the adopter's own choice. Refusing it up front makes
// that one clean failure instead.
func validateAdopterTags(include, exclude []string) error {
	var problems []error

	problems = append(problems, validateAdopterTagList("tck.WithIncludeTags", include)...)
	problems = append(problems, validateAdopterTagList("tck.WithExcludeTags", exclude)...)

	var both []string
	for _, tag := range exclude {
		if slices.Contains(include, tag) && !slices.Contains(both, tag) {
			both = append(both, tag)
		}
	}
	if len(both) > 0 {
		problems = append(problems, fmt.Errorf(
			"tck.WithIncludeTags and tck.WithExcludeTags both name %s: a tag is one or the other. "+
				"Excluding wins, so naming it twice says nothing the exclusion did not, and reads as "+
				"though the inclusion were in force", strings.Join(both, ", ")))
	}

	return errors.Join(problems...)
}

// validateAdopterTagList rejects a malformed tag and a capability tag, which
// are different mistakes: the first can match nothing, the second would put a
// second gate over a decision tck.WithCapabilities already makes.
func validateAdopterTagList(option string, tags []string) []error {
	var problems []error
	var capabilityTags []string

	for _, tag := range tags {
		if len(tag) < 2 || !strings.HasPrefix(tag, "@") || strings.TrimSpace(tag) != tag {
			problems = append(problems, fmt.Errorf(
				"%s names %q: a Gherkin tag starts with '@', has something after it, and carries no "+
					"surrounding whitespace", option, tag))
			continue
		}
		if _, gates := CapabilityForTag(tag); gates {
			capabilityTags = append(capabilityTags, tag)
		}
	}

	if len(capabilityTags) > 0 {
		problems = append(problems, fmt.Errorf(
			"%s names the TCK capability tag(s) %s: whether a capability-gated scenario runs is "+
				"tck.WithCapabilities' decision, and a second gate over the same tag would report a "+
				"capability skip as this suite's own selection, or the reverse. Declare or withhold "+
				"the capability instead", option, strings.Join(capabilityTags, ", ")))
	}

	return problems
}

func (c *config) eventTimeout() time.Duration {
	if c.EventTimeout <= 0 {
		return defaultEventTimeout
	}
	return c.EventTimeout
}

func (c *config) readyTimeout() time.Duration {
	if c.ReadyTimeout <= 0 {
		return defaultReadyTimeout
	}
	return c.ReadyTimeout
}

// domain is the OpenFeature domain this suite registers its providers under.
//
// It is suite-scoped rather than scenario-scoped on purpose. Registering a new
// provider in the same domain replaces the previous one, and the SDK shuts the
// replaced provider down; a fresh domain per scenario would instead leave every
// provider of the suite registered and running, which for a provider holding a
// network connection means leaking one connection per scenario.
func (c *config) domain() string {
	return fmt.Sprintf("tck/%s", c.Name)
}
