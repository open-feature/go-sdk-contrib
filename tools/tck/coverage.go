package tck

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/cucumber/godog"
)

// WHY THE CANONICAL SET IS CHECKED AGAINST ITSELF
//
// A conformance result is a claim that a provider was asked the canonical
// questions. A `go test -run` selector matching one scenario name, or a hook
// that skips a scenario, produces a green suite over a subset of them.
//
// A capability skip is not this. A gated scenario runs the gate and is listed
// with its reason; the question was put and declined. What this guards against
// is a scenario that never ran, or that something other than the gate skipped.
//
// The expectation is the embedded canonical assets, parsed by godog's own
// parser, so what the guard expects is exactly what a full run would have
// produced. Extension scenarios are excluded: an adopter's features are an
// addition to the canonical set and can neither complete it nor dilute it.

// canonicalScenario identifies one canonical scenario for the guard: the
// feature it belongs to and its name.
//
// Not the pickle id, which is assigned per parse and shifts when an extension
// filesystem is mounted alongside. Name within feature is stable, and the
// multiplicity of the key is what accounts for the rows of a Scenario Outline,
// which share a name.
type canonicalScenario struct {
	uri  string
	name string
}

func (s canonicalScenario) String() string {
	return fmt.Sprintf("%s: %s", s.uri, s.name)
}

// canonicalPickles is every scenario of the canonical set.
func canonicalPickles() ([]*godog.Scenario, error) {
	features, err := godog.TestSuite{
		// No tag filter, which is what makes this the whole canonical set
		// rather than whatever the run happened to select.
		Options: &godog.Options{FS: assets, Paths: []string{featuresPath}},
	}.RetrieveFeatures()
	if err != nil {
		return nil, err
	}

	var pickles []*godog.Scenario
	for _, feature := range features {
		pickles = append(pickles, feature.Pickles...)
	}

	if len(pickles) == 0 {
		return nil, fmt.Errorf("the embedded canonical assets under %s compile to no scenario at all",
			featuresPath)
	}
	return pickles, nil
}

// canonicalExpectation counts the results each canonical scenario must produce
// in a complete run.
func canonicalExpectation() (map[canonicalScenario]int, error) {
	pickles, err := canonicalPickles()
	if err != nil {
		return nil, err
	}

	expected := map[canonicalScenario]int{}
	for _, pickle := range pickles {
		expected[canonicalScenario{uri: pickle.Uri, name: pickle.Name}]++
	}
	return expected, nil
}

// checkEveryCapabilityGates returns an error for a declarable capability that
// gates no canonical scenario, which Appendix F requires to fail the run. Either
// the assets are not the ones this package thinks it ships, or a capability has
// outlived its scenarios, and in both cases a provider can declare it and be
// told nothing.
func checkEveryCapabilityGates() error {
	pickles, err := canonicalPickles()
	if err != nil {
		return err
	}

	gates := map[Capability]bool{}
	for _, pickle := range pickles {
		for _, tag := range pickle.Tags {
			if capability, known := CapabilityForTag(tag.Name); known {
				gates[capability] = true
			}
		}
	}

	var dead []error
	for _, capability := range declarableCapabilities() {
		if !gates[capability] {
			dead = append(dead, fmt.Errorf("capability %s gates no canonical scenario", capability.Tag()))
		}
	}
	return errors.Join(dead...)
}

// checkCanonicalCoverage fails the suite unless every canonical scenario ran or
// was declined by the capability gate.
func (r *runner) checkCanonicalCoverage() {
	expected, err := canonicalExpectation()
	if err != nil {
		r.t.Errorf("tck [%s]: could not establish which canonical scenarios this run "+
			"should have executed, so its result cannot be trusted: %v", r.cfg.Name, err)
		return
	}

	r.mu.Lock()
	gaps := canonicalGaps(expected, r.results)
	r.mu.Unlock()

	if len(gaps) == 0 {
		return
	}

	r.t.Errorf("tck [%s]: %d canonical scenario(s) did not run, so this is not a "+
		"conformance run:\n%s\n"+
		"Every scenario in the embedded assets under %s has to run. One the provider does not "+
		"support is declined through tck.WithCapabilities, which lists it as skipped with its "+
		"reason; a -run selector, or a step or hook that skips it, leaves the question unasked.",
		r.cfg.Name, len(gaps), strings.Join(gaps, "\n"), featuresPath)
}

// canonicalGaps returns one line per canonical scenario that came up short.
// Extension results never close a gap.
func canonicalGaps(expected map[canonicalScenario]int, results []scenarioResult) []string {
	ran := map[canonicalScenario]int{}
	refused := map[canonicalScenario]int{}

	for _, result := range results {
		if !isCanonicalFeature(result.uri) {
			continue
		}
		key := canonicalScenario{uri: result.uri, name: result.name}
		if result.outcome == outcomeSkipped && !result.skip.byGate {
			refused[key]++
			continue
		}
		ran[key]++
	}

	var gaps []string
	for key, want := range expected {
		got := ran[key]
		if got >= want {
			continue
		}
		detail := fmt.Sprintf("  - %s: %d of %d ran", key, got, want)
		if n := refused[key]; n > 0 {
			detail += fmt.Sprintf(" (%d skipped by something other than the capability gate)", n)
		}
		gaps = append(gaps, detail)
	}
	sort.Strings(gaps)

	return gaps
}
