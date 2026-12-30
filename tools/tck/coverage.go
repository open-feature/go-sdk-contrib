package tck

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	messages "github.com/cucumber/messages/go/v34"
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

// picklesOf is every scenario of a set of feature files, parsed by godog's own
// parser.
func picklesOf(features featureSet) ([]*godog.Scenario, error) {
	parsed, err := godog.TestSuite{
		// No tag filter, which is what makes this the whole set rather than
		// whatever the run happens to select.
		Options: &godog.Options{FS: features.fsys, Paths: features.paths},
	}.RetrieveFeatures()
	if err != nil {
		return nil, err
	}

	var pickles []*godog.Scenario
	for _, feature := range parsed {
		pickles = append(pickles, feature.Pickles...)
	}
	return pickles, nil
}

// canonicalPickles is every scenario of the canonical set.
func canonicalPickles() ([]*godog.Scenario, error) {
	pickles, err := picklesOf(canonicalFeatures())
	if err != nil {
		return nil, err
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

// basicScenarioNames is the names of the canonical scenarios without a
// capability tag.
func basicScenarioNames() (map[string]bool, error) {
	pickles, err := canonicalPickles()
	if err != nil {
		return nil, err
	}

	names := map[string]bool{}
	for _, pickle := range pickles {
		gated := slices.ContainsFunc(pickle.Tags, func(tag *messages.PickleTag) bool {
			_, known := CapabilityForTag(tag.Name)
			return known
		})
		if !gated {
			names[pickle.Name] = true
		}
	}
	return names, nil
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

// checkCanonicalCoverage fails the conformance result unless every canonical
// scenario ran or was declined by the capability gate.
func (r *runner) checkCanonicalCoverage(t *testing.T, p *phase) {
	expected, err := canonicalExpectation()
	if err != nil {
		t.Errorf("tck [%s]: could not establish which canonical scenarios this run "+
			"should have executed, so its result cannot be trusted: %v", r.cfg.Name, err)
		return
	}

	r.mu.Lock()
	gaps := canonicalGaps(expected, p.results)
	r.mu.Unlock()

	if len(gaps) == 0 {
		p.complete = true
		return
	}

	t.Errorf("tck [%s]: %d canonical scenario(s) did not run, so this is not a "+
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

// checkClaimsAreTestable refuses a claim that no canonical scenario can test.
//
// A scenario runs only when all its capabilities are claimed, so a claim whose
// scenarios all need a second one, such as @events alone, would be a statement
// the run never tests. The error names what to add.
func checkClaimsAreTestable(claimed capabilitySet) error {
	pickles, err := canonicalPickles()
	if err != nil {
		return fmt.Errorf("could not tell which claims the canonical scenarios can test: %w", err)
	}

	testable := capabilitySet{}
	// missing lists, per claim, what each of its scenarios still needs.
	missing := map[Capability][][]Capability{}
	for _, pickle := range pickles {
		var needs, unclaimed []Capability
		for _, tag := range pickle.Tags {
			capability, known := CapabilityForTag(tag.Name)
			if !known {
				continue
			}
			needs = append(needs, capability)
			if !claimed.has(capability) {
				unclaimed = append(unclaimed, capability)
			}
		}
		for _, capability := range needs {
			if len(unclaimed) == 0 {
				testable[capability] = struct{}{}
			} else {
				missing[capability] = append(missing[capability], unclaimed)
			}
		}
	}

	var problems []error
	for _, capability := range claimed.sorted() {
		if testable.has(capability) {
			continue
		}
		problems = append(problems, fmt.Errorf(
			"tck.WithCapabilities claims %s, but no canonical scenario can test it with these "+
				"claims, because each one needs more than that: add %s, or remove the claim",
			capability, smallestAdditions(missing[capability])))
	}
	return errors.Join(problems...)
}

// smallestAdditions words the fewest capabilities whose claim lets one of the
// scenarios run, each alternative once.
func smallestAdditions(options [][]Capability) string {
	fewest := 0
	for _, option := range options {
		if fewest == 0 || len(option) < fewest {
			fewest = len(option)
		}
	}

	var alternatives []string
	for _, option := range options {
		if len(option) != fewest {
			continue
		}
		tags := make([]string, len(option))
		for i, capability := range option {
			tags[i] = capability.Tag()
		}
		if words := strings.Join(tags, " and "); !slices.Contains(alternatives, words) {
			alternatives = append(alternatives, words)
		}
	}
	return strings.Join(alternatives, ", or ")
}

// checkExtensionCoverage fails the own tests unless every extension scenario
// ran, whatever its outcome. One a -run selector left out has no result.
func (r *runner) checkExtensionCoverage(t *testing.T, p *phase, expected []*godog.Scenario) {
	r.mu.Lock()
	defer r.mu.Unlock()

	ran := map[canonicalScenario]int{}
	for _, result := range p.results {
		ran[canonicalScenario{uri: result.uri, name: result.name}]++
	}

	var missing []string
	for _, pickle := range expected {
		key := canonicalScenario{uri: pickle.Uri, name: pickle.Name}
		if ran[key] == 0 {
			missing = append(missing, "  - "+key.String())
			continue
		}
		ran[key]--
	}
	p.complete = len(missing) == 0
	if len(missing) > 0 {
		sort.Strings(missing)
		t.Errorf("tck [%s]: %d extension scenario(s) did not run, so the own tests have no "+
			"complete result:\n%s", r.cfg.Name, len(missing), strings.Join(missing, "\n"))
	}
}

// checkSomethingRan fails own tests of which no scenario ran and none was
// skipped by the capability gate. A tag selection that matched nothing, or steps
// that skip every scenario, leaves nothing to pass; a gate skip shows the
// selection matched something the provider does not claim.
func (r *runner) checkSomethingRan(t *testing.T, p *phase) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(p.results) == 0 {
		return
	}
	for _, result := range p.results {
		if result.outcome != outcomeSkipped || result.skip.byGate {
			return
		}
	}
	t.Errorf("tck [%s]: no extension scenario ran: tck.WithIncludeTags or tck.WithExcludeTags, or a "+
		"step or hook of the suite's own, left out every one", r.cfg.Name)
}
