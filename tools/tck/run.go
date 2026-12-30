package tck

import (
	"context"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

// Run executes the OpenFeature Provider Conformance Suite against the provider
// the options describe.
//
// Two required options and a third that depends on how the backend is run:
//
//	tck.Run(t,
//	    tck.WithName("my-provider"),
//	    tck.WithComposeFile("testdata/docker-compose.yaml"),
//	    tck.WithBackendPorts(8013),
//	    tck.WithProviderFromEndpoint(newProvider),
//	    tck.WithCapabilities(tck.Events, tck.Object),
//	)
//
// A provider with no backend supplies its own control and builds its provider
// without an endpoint — see WithControl and WithProvider. Everything else has a
// working default, and a missing required option is reported here by name rather
// than failing later inside a step.
//
// A run gives two results, and the test fails when either one fails:
// "conformance", the canonical scenarios, and "own tests", the adopter's
// extension scenarios (see WithFeatures). Each is a subtest, and each scenario
// a subtest of it, so a failure names both and -run selects a scenario the usual
// way.
//
// The conformance result fails unless every canonical scenario produced an
// outcome — see checkCanonicalCoverage. A scenario whose capability is not
// claimed has produced one; a scenario filtered out of the run has not, and a
// report describing a subset of the canonical set is not a conformance result.
//
// A run-integrity check that fails — a changed asset set, a capability that
// gates nothing, a reserved or unknown tag on a collected scenario, or a check
// that cannot be performed — means there is no result at all: the test fails
// before any scenario runs.
//
// Scenarios run serially, and that is enforced rather than merely preferred.
// Backend state — which flags are seeded, whether the backend is reachable — is
// global to the suite, so concurrent scenarios corrupt each other: one
// scenario's reconnect restores the backend underneath another's disconnect
// assertion. The resulting failure looks like a flaky provider rather than a
// broken test, which makes it expensive to diagnose.
func Run(t *testing.T, opts ...Option) {
	t.Helper()

	// In force where the scenarios execute rather than only in this module's
	// own tests, which is why it is here and not in a _test.go file. See
	// canonicalAssetsDigest.
	if err := checkAssets(); err != nil {
		t.Fatalf("tck: no result, a run-integrity check failed: %v", err)
	}
	if err := checkGodog(); err != nil {
		t.Fatalf("tck: no result, a run-integrity check failed: %v", err)
	}

	cfg := newConfig(opts)

	if err := cfg.validate(); err != nil {
		t.Fatalf("tck: invalid configuration:\n%v", err)
	}

	caps, err := newCapabilitySet(cfg.Capabilities)
	if err != nil {
		t.Fatalf("tck: invalid configuration:\n%v", err)
	}

	if err := checkCollectedTags(cfg); err != nil {
		t.Fatalf("tck [%s]: no result, a run-integrity check failed:\n%v", cfg.Name, err)
	}

	if cfg.compose != nil {
		// The stack outlives every scenario and is brought down once, after
		// the last one. See WithComposeFile for why it is never restarted.
		endpoint, control, stop, err := startCompose(context.Background(), cfg.compose)
		if err != nil {
			t.Fatalf("tck [%s]: %v", cfg.Name, err)
		}
		t.Cleanup(stop)

		cfg.Control = control
		factory := cfg.NewProviderFromEndpoint
		cfg.NewProvider = func(ctx context.Context) (openfeature.FeatureProvider, error) {
			return factory(ctx, endpoint)
		}
	}

	r := &runner{cfg: *cfg, caps: caps, t: t}

	t.Logf("tck [%s]: backend under test is %s; claimed capabilities %s",
		cfg.Name, cfg.Control.Description(), formatCapabilities(caps.sorted()))

	defer r.shutdown()

	conformance := r.runPhase("conformance", func(t *testing.T, p *phase) {
		// The adopter's steps and hooks are not registered here, so canonical
		// steps bind to this package's definitions alone.
		r.runFeatures(t, canonicalFeatures(), nil)
		r.checkCanonicalCoverage(t, p)
	})

	var own *phase
	if cfg.ExtensionFeatures != nil {
		own = r.runPhase("own tests", r.runOwnTests)
	}

	r.reportSkips()
	r.printResults(os.Stdout, conformance, own)
}

// phase is one of the two runs a suite makes, and the result it gives.
type phase struct {
	name string

	// results is what became of each scenario, and skipReasons why the suite
	// refused the ones it did, keyed by scenario id. The ids are per parse, so
	// each run keeps its own.
	results     []scenarioResult
	skipReasons map[string]skipReason

	// ran is set once the phase's subtest ran, and passed is its outcome.
	ran, passed bool
}

// runPhase runs one of the two phases as a subtest, which is what gives each its
// own result.
func (r *runner) runPhase(name string, run func(t *testing.T, p *phase)) *phase {
	p := &phase{name: name}
	r.mu.Lock()
	r.phase = p
	r.mu.Unlock()

	p.passed = r.t.Run(name, func(t *testing.T) {
		p.ran = true
		run(t, p)
	})
	if !p.ran {
		r.t.Errorf("tck [%s]: the %s scenarios did not run: a -run selector left them out, so "+
			"there is no result", r.cfg.Name, name)
	}
	return p
}

// runFeatures runs one set of feature files. extension registers the adopter's
// steps, and is nil for the canonical set.
func (r *runner) runFeatures(t *testing.T, features featureSet, extension func(*godog.ScenarioContext)) {
	status := godog.TestSuite{
		Name:                r.cfg.Name,
		ScenarioInitializer: r.initializeScenario(extension),
		Options: &godog.Options{
			Format: "pretty",
			Output: os.Stdout,
			// The canonical Gherkin comes embedded in the spec module this
			// package depends on, so an adopting module needs no submodule and
			// no particular directory layout.
			FS:    features.fsys,
			Paths: features.paths,
			// Scenarios become subtests of t.
			TestingT: t,
			// Serial. See the doc comment of Run.
			Concurrency: 1,
			// An undefined or pending step is a failure, not a silent pass. The
			// canonical feature files come from the specification, so a step with
			// no definition means this package has fallen behind them.
			Strict:   true,
			NoColors: true,
		},
	}.Run()

	r.checkHiddenFailures(t)

	if status != 0 && !t.Failed() {
		t.Errorf("tck [%s]: the run failed with exit status %d", r.cfg.Name, status)
	}
}

// runOwnTests runs the adopter's extension scenarios. A file that does not load
// fails them, and them only.
func (r *runner) runOwnTests(t *testing.T, p *phase) {
	features, err := r.cfg.extensionFeatures()
	if err != nil {
		t.Errorf("tck [%s]: %v", r.cfg.Name, err)
		return
	}
	expected, err := picklesOf(features)
	if err != nil {
		t.Errorf("tck [%s]: an extension feature file could not be loaded: %v", r.cfg.Name, err)
		return
	}

	if len(expected) == 0 {
		t.Errorf("tck [%s]: the extension feature files hold no scenario, so there is nothing to "+
			"pass: check for a file without scenarios or an Examples table without rows", r.cfg.Name)
		return
	}

	r.runFeatures(t, features, r.cfg.ExtensionSteps)
	r.checkExtensionCoverage(t, p, expected)
	r.checkSomethingRan(t, p)
}

// runner holds everything that outlives a single scenario.
type runner struct {
	cfg  config
	caps capabilitySet
	t    *testing.T

	mu    sync.Mutex
	skips []skippedScenario

	// phase is the run in progress; see current.
	phase *phase
}

// skippedScenario records a scenario that did not run because the capability it
// needs was not claimed.
//
// inexpressible carries the property of the Go SDK that made the declaration
// impossible, and is empty for the ordinary case. The two are kept apart all
// the way to the printed reason because only the first describes the provider.
// See inexpressibleCapabilities.
type skippedScenario struct {
	name          string
	capability    Capability
	inexpressible string
}

// current is the run in progress. It is created on first use because tests build
// the runner as a struct literal. The caller holds r.mu.
func (r *runner) current() *phase {
	if r.phase == nil {
		r.phase = &phase{}
	}
	return r.phase
}

// initializeScenario binds the steps and hooks of one scenario. extension
// registers the adopter's own, and is nil for a canonical scenario.
func (r *runner) initializeScenario(extension func(*godog.ScenarioContext)) func(*godog.ScenarioContext) {
	return func(ctx *godog.ScenarioContext) {
		trace := &stepTrace{}
		ctx.Before(r.beforeScenario)
		ctx.StepContext().After(trace.afterStep)

		registerProviderSteps(ctx)
		registerFlagSteps(ctx)
		registerEventSteps(ctx)

		// An adopter's steps go last, so a collision with a TCK expression is
		// godog's ambiguity error naming both rather than a silent override in
		// either direction.
		if extension != nil {
			extension(ctx)
		}
		ctx.StepContext().After(trace.afterAllStepHooks)

		// After any hook of the adopter's: the teardown so that theirs still see
		// the provider under test, and the record so that it sees their errors.
		ctx.After(r.afterScenario)
		ctx.After(r.recordResult(trace))
	}
}

// beforeScenario gates on capabilities and resets the backend.
//
// Returning an error wrapping godog.ErrSkip skips the scenario and every step
// in it without failing the suite, which is exactly the semantics an
// unclaimed capability calls for: the scenario is reported, visibly, as not
// run.
func (r *runner) beforeScenario(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
	if capability, expired := expiredReservation(sc); expired {
		return ctx, fmt.Errorf(
			"scenario %q carries %s, which this suite still lists as a reserved capability. A "+
				"reserved capability cannot be declared, so without this check the scenario would "+
				"be reported as skipped for a capability no adopter is able to claim -- a question "+
				"put and silently withdrawn. The specification has grown scenarios for %s: delete "+
				"it from reservedCapabilities in capability.go, which is the only change needed",
			sc.Name, capability.Tag(), capability)
	}

	if tag, unknown := unknownCapabilityTag(sc); unknown {
		return ctx, fmt.Errorf(
			"canonical scenario %q (%s) carries the tag %s, which this suite's capability "+
				"vocabulary does not know. The specification has grown a capability this "+
				"implementation has not learned, and the failure this check prevents is a quiet "+
				"one: an unknown tag gates nothing, so this scenario stays mandatory for every "+
				"adopter, and a provider that legitimately withholds the new capability shows an "+
				"unexplained failure while every other provider stays green. Add the capability "+
				"to capability.go -- a constant with the tag as its value, and a line in "+
				"allCapabilities -- and then decide for each adoption in this repository whether "+
				"to declare it. Tags on an adopter's own extension features under %s/ are not "+
				"subject to this and stay free",
			sc.Name, sc.Uri, tag, extensionsRoot)
	}

	// Ahead of the capability gate on purpose: a scenario this suite's own
	// configuration left out is not a capability the provider withheld, and
	// reporting it as one would put an adopter's selection into the conformance
	// skip report.
	if reason, skip := r.adopterTagSkip(sc); skip {
		r.noteSkip(sc.Id, skipReason{text: reason})
		return ctx, fmt.Errorf("%w: %s", godog.ErrSkip, reason)
	}

	if capability, missing := r.missingCapability(sc); missing {
		reason, inexpressible := capability.IsInexpressible()
		r.recordSkip(sc.Name, capability, reason)
		if inexpressible {
			r.noteSkip(sc.Id, skipReason{byGate: true, text: fmt.Sprintf(
				"requires %s, which the Go SDK cannot express, so this says nothing about the provider",
				capability.Tag())})
			return ctx, fmt.Errorf(
				"%w: scenario requires capability %s (Gherkin tag %s), which the Go SDK cannot express: %s. "+
					"This skip says nothing about the provider under test -- no provider written against this "+
					"SDK can be asked the question, and the suite refuses the declaration rather than leaving "+
					"it to adopters. Claimed capabilities: %s",
				godog.ErrSkip, capability, capability.Tag(), reason, formatCapabilities(r.caps.sorted()))
		}
		r.noteSkip(sc.Id, skipReason{byGate: true, text: fmt.Sprintf(
			"not claimed: %s", r.unclaimed(sc))})
		return ctx, fmt.Errorf(
			"%w: scenario requires capability %s (Gherkin tag %s), which this provider does not claim. Claimed capabilities: %s",
			godog.ErrSkip, capability, capability.Tag(), formatCapabilities(r.caps.sorted()))
	}

	ctx = withState(ctx, newScenarioState(&r.cfg))

	if err := r.cfg.Control.PrepareScenario(ctx); err != nil {
		return ctx, fmt.Errorf("could not reset %s before scenario %q: %w",
			r.cfg.Control.Description(), sc.Name, err)
	}

	return ctx, nil
}

// afterScenario tears the scenario down. A skipped scenario has no state, which
// is not an error.
func (r *runner) afterScenario(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
	if state, stateErr := stateFrom(ctx); stateErr == nil {
		return ctx, state.teardown()
	}
	// Returning err here would have godog report it a second time, as the
	// hook's own.
	return ctx, nil
}

// unclaimed names every capability a scenario needs that is not claimed.
func (r *runner) unclaimed(sc *godog.Scenario) string {
	var tags []string
	for _, tag := range sc.Tags {
		if capability, gates := CapabilityForTag(tag.Name); gates && !r.caps.has(capability) {
			tags = append(tags, tag.Name)
		}
	}
	return strings.Join(tags, " and ")
}

// missingCapability reports the first capability a scenario needs that the
// provider did not claim.
//
// Tags that do not map to a capability gate nothing, so the canonical feature
// files stay free to carry organisational tags.
func (r *runner) missingCapability(sc *godog.Scenario) (Capability, bool) {
	for _, tag := range sc.Tags {
		capability, gates := CapabilityForTag(tag.Name)
		if !gates {
			continue
		}
		if !r.caps.has(capability) {
			return capability, true
		}
	}
	return "", false
}

// adopterTagSkip reports why this suite's own tag selection leaves a scenario
// out, or false when the scenario is selected. See WithIncludeTags and
// WithExcludeTags.
//
// It is the capability gate's neighbour and deliberately not its equal: that
// gate answers a question about the provider, this one answers a question about
// how an adoption chose to divide its own extension features. The canonical
// scenarios are therefore exempt, by the same URI partition the coverage guard
// keys on.
//
// A capability tag cannot reach it in either list — validateAdopterTags refuses
// one at suite start — so this gate cannot skip what capabilities() already
// gates. Like the capability gate it reads the tags from the scenario godog
// parsed, so it cannot disagree with the run about which tags a scenario
// carries.
func (r *runner) adopterTagSkip(sc *godog.Scenario) (string, bool) {
	if isCanonicalScenario(sc) {
		return "", false
	}

	// Excluding wins over including, so a scenario parked by an exclusion stays
	// parked however broadly the include set is drawn.
	var carried []string
	for _, tag := range sc.Tags {
		if slices.Contains(r.cfg.ExcludeTags, tag.Name) {
			carried = append(carried, tag.Name)
		}
	}
	if len(carried) > 0 {
		return fmt.Sprintf(
			"extension scenario carries %s, which tck.WithExcludeTags names. This suite selected it "+
				"out; the skip says nothing about the provider",
			strings.Join(carried, ", ")), true
	}

	// An include set filters rather than hints: an extension scenario carrying
	// none of its tags is left out, an untagged scenario among them. See
	// WithIncludeTags for why the forgiving reading is the dangerous one.
	if len(r.cfg.IncludeTags) == 0 {
		return "", false
	}
	for _, tag := range sc.Tags {
		if slices.Contains(r.cfg.IncludeTags, tag.Name) {
			return "", false
		}
	}
	return fmt.Sprintf(
		"extension scenario carries none of %s, which tck.WithIncludeTags requires. This suite "+
			"selected it out; the skip says nothing about the provider",
		strings.Join(r.cfg.IncludeTags, ", ")), true
}

// expiredReservation reports whether a scenario carries the tag of a capability
// this suite still treats as reserved.
//
// It is the expiry check on reservedCapabilities. A reserved capability cannot
// be declared, so when the specification adds the first scenario for one, every
// adopter's run would report that scenario as skipped for a capability nobody
// is permitted to claim: well-formed report, green suite, scenario never
// executed by anybody. Nothing else in the suite would notice, the
// under-collection guard being satisfied by a scenario that was collected and
// gated rather than dropped.
//
// The tags come from the scenario godog parsed, which is the parser the runner
// itself uses, so the check cannot disagree with the run about which tags a
// scenario carries -- feature-level tags and tags on an Examples block
// included.
func expiredReservation(sc *godog.Scenario) (Capability, bool) {
	for _, tag := range sc.Tags {
		capability, known := CapabilityForTag(tag.Name)
		if known && capability.IsReserved() {
			return capability, true
		}
	}
	return "", false
}

// unknownCapabilityTag reports whether a canonical scenario carries a tag this
// suite's vocabulary cannot resolve.
//
// It is expiredReservation reversed: that one catches a tag the vocabulary
// still holds and the assets have grown scenarios for, this one a tag the
// assets carry and the vocabulary has never heard of. See allCapabilities for
// why ignoring it is not the tolerant option it looks like.
//
// Only canonical scenarios are subject to it: a vendor's organisational tags
// are theirs to choose, so the check is scoped by the same URI partition the
// coverage guard and the Messages stream key on. Like expiredReservation it
// reads the tags from the scenario godog parsed.
func unknownCapabilityTag(sc *godog.Scenario) (string, bool) {
	if !isCanonicalScenario(sc) {
		return "", false
	}
	for _, tag := range sc.Tags {
		if _, known := CapabilityForTag(tag.Name); !known {
			return tag.Name, true
		}
	}
	return "", false
}

// isCanonicalScenario reports whether a scenario came from the embedded
// canonical assets rather than from an adopter's extension features.
//
// The two are mounted at their own path prefixes so that the URIs in the
// results partition the run -- see extensionsRoot. This is that partition read
// back.
func isCanonicalScenario(sc *godog.Scenario) bool {
	return strings.HasPrefix(sc.Uri, featuresPath+"/")
}

func (r *runner) recordSkip(scenario string, capability Capability, inexpressible string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.skips = append(r.skips, skippedScenario{
		name:          scenario,
		capability:    capability,
		inexpressible: inexpressible,
	})
}

// reportSkips prints every capability-gated skip with its reason.
//
// A conformance suite that quietly goes green on scenarios it did not run is
// worse than no suite at all, so the skips and the reason for each are
// surfaced next to the result rather than left to be inferred from a scenario
// count.
func (r *runner) reportSkips() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.skips) == 0 {
		r.t.Logf("tck [%s]: every applicable scenario ran; no capability was left unclaimed",
			r.cfg.Name)
		return
	}

	sorted := make([]skippedScenario, len(r.skips))
	copy(sorted, r.skips)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].capability != sorted[j].capability {
			return sorted[i].capability < sorted[j].capability
		}
		return sorted[i].name < sorted[j].name
	})

	withheld, unaskable := 0, 0
	for _, s := range sorted {
		if s.inexpressible == "" {
			withheld++
		} else {
			unaskable++
		}
	}

	// The headline splits the two only when both are present, so the common
	// case reads as it always did. Conflating them would tell a reader that a
	// provider declined something no provider in this language can be asked.
	headline := fmt.Sprintf("tck [%s]: %d scenario(s) skipped as not claimed.",
		r.cfg.Name, len(sorted))
	if unaskable > 0 {
		headline = fmt.Sprintf(
			"tck [%s]: %d scenario(s) skipped -- %d as not claimed by this "+
				"provider, %d because the Go SDK cannot express it and no provider here could.",
			r.cfg.Name, len(sorted), withheld, unaskable)
	}

	report := []string{
		headline,
		"These were NOT run and are NOT part of the conformance result:",
	}
	for _, s := range sorted {
		report = append(report,
			fmt.Sprintf("  - %s", s.name),
			fmt.Sprintf("      needs %s (tag %s)", s.capability, s.capability.Tag()))
		if s.inexpressible != "" {
			report = append(report,
				fmt.Sprintf("      the Go SDK cannot express it, so this says nothing about the provider: %s",
					s.inexpressible))
		}
	}
	report = append(report, "Claimed capabilities: "+formatCapabilities(r.caps.sorted()))

	r.t.Log(strings.Join(report, "\n"))
}

// shutdown releases a provider still registered when the suite ends. Each
// scenario releases its own, so this covers one whose teardown never ran.
func (r *runner) shutdown() {
	if err := releaseProvider(r.cfg.domain()); err != nil {
		r.t.Logf("tck [%s]: %v", r.cfg.Name, err)
	}
}
