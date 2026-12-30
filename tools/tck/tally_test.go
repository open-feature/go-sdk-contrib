package tck

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// helperVariable names the helper test a re-run of this binary is meant to run.
const helperVariable = "TCK_HELPER_TEST"

// runHelper re-runs this test binary on one helper test and returns what it
// printed. A whole suite's output, its exit status included, can only be seen
// from outside, and without -test.v it holds what a passing run shows.
func runHelper(t *testing.T, name string, args ...string) (string, error) {
	t.Helper()

	cmd := exec.Command(os.Args[0], append([]string{"-test.run=^" + name + "$"}, args...)...)
	cmd.Env = append(os.Environ(), helperVariable+"="+name)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// onlyAsHelper skips a helper test unless runHelper asked for it.
func onlyAsHelper(t *testing.T) {
	t.Helper()
	// The variable may name one scenario of the helper, as -test.run does.
	if asked, _, _ := strings.Cut(os.Getenv(helperVariable), "/"); asked != t.Name() {
		t.Skip("run by runHelper")
	}
}

// inMemorySuite is a suite that needs no backend and declares no capability,
// with the options a test adds.
func inMemorySuite(t *testing.T, extra ...Option) {
	t.Helper()

	Run(t, append([]Option{
		WithName("helper"),
		WithControl(plainMemoryControl{}),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			flags, err := CanonicalFlagSet()
			if err != nil {
				return nil, err
			}
			return memprovider.NewInMemoryProvider(flags), nil
		}),
		WithCapabilities(),
	}, extra...)...)
}

// vendorFeature wraps scenarios as an adopter's extension feature.
func vendorFeature(scenarios string) Option {
	return WithFeatures(fstest.MapFS{
		"vendor.feature": {Data: []byte("Feature: vendor\n" + scenarios)},
	})
}

var tallyLine = regexp.MustCompile(`tck \[helper\]: (conformance|own tests): (passed|failed|no result), ` +
	`(\d+) scenario\(s\): (\d+) passed, (\d+) failed, (\d+) skipped`)

// verdict returns what the output says about one of the two results.
func verdict(t *testing.T, output, result string) string {
	t.Helper()

	for _, m := range tallyLine.FindAllStringSubmatch(output, -1) {
		if m[1] == result {
			return m[2]
		}
	}
	t.Fatalf("the suite printed no %s result:\n%s", result, output)
	return ""
}

// tally returns the four numbers of one result's printed tally.
func tally(t *testing.T, output, result string) (total, passed, failed, skipped int) {
	t.Helper()

	var m []string
	for _, match := range tallyLine.FindAllStringSubmatch(output, -1) {
		if match[1] == result {
			m = match
		}
	}
	if m == nil {
		t.Fatalf("the suite printed no %s tally:\n%s", result, output)
	}
	numbers := make([]int, 4)
	for i := range numbers {
		n, err := strconv.Atoi(m[i+3])
		if err != nil {
			t.Fatalf("reading the tally: %v", err)
		}
		numbers[i] = n
	}
	return numbers[0], numbers[1], numbers[2], numbers[3]
}

func TestHelperGreenSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t)
}

// godog counts a skipped scenario as passed, so the suite prints a tally of its
// own, and prints it when nothing failed too.
func TestAGreenRunPrintsWhatWasSkipped(t *testing.T) {
	output, err := runHelper(t, "TestHelperGreenSuite")
	if err != nil {
		t.Fatalf("the helper suite failed: %v\n%s", err, output)
	}

	total, passed, failed, skipped := tally(t, output, "conformance")
	if passed == 0 || skipped == 0 || failed != 0 || total != passed+skipped {
		t.Errorf("tally is %d scenarios, %d passed, %d failed, %d skipped; want some passed, "+
			"some skipped and none failed", total, passed, failed, skipped)
	}

	want := "skipped A configuration change is signalled and applied: not claimed: @events and " +
		"@configuration-change"
	if !strings.Contains(output, want) {
		t.Errorf("the tally does not say why a scenario was skipped, want %q:\n%s", want, output)
	}
}

func TestHelperMixedSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature(`
  Scenario: passes
    Given a vendor step that passes
  Scenario: fails
    Given a vendor step that fails
  Scenario: skips itself
    Given a vendor step that skips
`),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^a vendor step that passes$`, func() error { return nil })
			ctx.Step(`^a vendor step that fails$`, func() error { return errors.New("no") })
			ctx.Step(`^a vendor step that skips$`, func() error { return godog.ErrSkip })
		}),
	)
}

func TestTheOwnTestsAreCountedApart(t *testing.T) {
	canonical, err := runHelper(t, "TestHelperGreenSuite")
	if err != nil {
		t.Fatalf("the helper suite failed: %v\n%s", err, canonical)
	}
	_, passed, _, skipped := tally(t, canonical, "conformance")

	output, err := runHelper(t, "TestHelperMixedSuite")
	if err == nil {
		t.Fatalf("a suite with a failing scenario passed:\n%s", output)
	}

	_, conformancePassed, conformanceFailed, conformanceSkipped := tally(t, output, "conformance")
	if conformancePassed != passed || conformanceFailed != 0 || conformanceSkipped != skipped {
		t.Errorf("extension scenarios changed the conformance tally: %d passed, %d failed, %d skipped",
			conformancePassed, conformanceFailed, conformanceSkipped)
	}
	if v := verdict(t, output, "conformance"); v != "passed" {
		t.Errorf("conformance is %q although only an extension scenario failed", v)
	}
	_, ownPassed, ownFailed, ownSkipped := tally(t, output, "own tests")
	if ownPassed != 1 || ownFailed != 1 || ownSkipped != 1 {
		t.Errorf("own tests: %d passed, %d failed, %d skipped, want one of each",
			ownPassed, ownFailed, ownSkipped)
	}
	if v := verdict(t, output, "own tests"); v != "failed" {
		t.Errorf("own tests are %q although one failed", v)
	}
	want := "skipped skips itself: skipped by a step or hook of the suite's own"
	if !strings.Contains(output, want) {
		t.Errorf("want %q in:\n%s", want, output)
	}
}

func TestHelperTagSelectionSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature(`
  @mine
  Scenario: selected
    Given a vendor step that passes
  @mine @parked
  Scenario: parked
    Given a vendor step that passes
  Scenario: somebody else's
    Given a vendor step that passes
`),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^a vendor step that passes$`, func() error { return nil })
		}),
		WithIncludeTags("@mine"),
		WithExcludeTags("@parked"),
	)
}

// A scenario the adopter's tag selection leaves out says so next to the result,
// as one the capability gate refuses does.
func TestASkipByAdopterTagNamesTheTag(t *testing.T) {
	output, err := runHelper(t, "TestHelperTagSelectionSuite")
	if err != nil {
		t.Fatalf("the helper suite failed: %v\n%s", err, output)
	}

	for _, want := range []string{
		"skipped parked: extension scenario carries @parked, which tck.WithExcludeTags names",
		"skipped somebody else's: extension scenario carries none of @mine, which tck.WithIncludeTags requires",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("want %q in:\n%s", want, output)
		}
	}
}

// A run over part of the canonical set is not a conformance run.
func TestARunSelectionThatLeavesCanonicalScenariosOutFails(t *testing.T) {
	for _, tc := range []struct{ selection, want string }{
		{"TestHelperGreenSuite/conformance/An_integer_flag_resolves_as_an_integer", "canonical scenario(s) did not run"},
		{"TestHelperGreenSuite/An_integer_flag_resolves_as_an_integer", "the conformance scenarios did not run"},
	} {
		output, err := runHelper(t, tc.selection)
		if err == nil {
			t.Fatalf("-run %s passed:\n%s", tc.selection, output)
		}
		if !strings.Contains(output, tc.want) {
			t.Errorf("-run %s does not say %q:\n%s", tc.selection, tc.want, output)
		}
	}
}

func TestHelperHookSkippingSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithSteps(func(ctx *godog.ScenarioContext) {
		ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
			if sc.Name == "An integer flag resolves as an integer" {
				return ctx, godog.ErrSkip
			}
			return ctx, nil
		})
	}))
}

// An adopter's hooks run for their own scenarios only, so they cannot skip a
// canonical one.
func TestAnAdopterHookDoesNotReachCanonicalScenarios(t *testing.T) {
	green, err := runHelper(t, "TestHelperGreenSuite")
	if err != nil {
		t.Fatalf("the helper suite failed: %v\n%s", err, green)
	}
	output, err := runHelper(t, "TestHelperHookSkippingSuite")
	if err != nil {
		t.Fatalf("an adopter's hook changed the canonical run: %v\n%s", err, output)
	}
	_, want, _, _ := tally(t, green, "conformance")
	if _, got, _, _ := tally(t, output, "conformance"); got != want {
		t.Errorf("%d canonical scenarios passed with the hook, %d without it", got, want)
	}
}

// Only the capability gate may skip a canonical scenario.
func TestOnlyASkipByTheGateCounts(t *testing.T) {
	expected := map[canonicalScenario]int{{uri: featuresPath + "/a.feature", name: "one"}: 1}
	result := scenarioResult{uri: featuresPath + "/a.feature", name: "one", outcome: outcomeSkipped}

	if gaps := canonicalGaps(expected, []scenarioResult{result}); len(gaps) != 1 {
		t.Errorf("a scenario skipped outside the gate counted as run: %v", gaps)
	}
	result.skip.byGate = true
	if gaps := canonicalGaps(expected, []scenarioResult{result}); len(gaps) != 0 {
		t.Errorf("a scenario the gate skipped counted as not run: %v", gaps)
	}
}

func TestHelperDeadCapabilitySuite(t *testing.T) {
	onlyAsHelper(t)
	// A capability in the vocabulary that no scenario carries. This process
	// runs nothing else, so the vocabulary is not restored.
	allCapabilities = append(allCapabilities, Capability("@ghost"))
	inMemorySuite(t)
}

// Appendix F: a declarable capability that gates no scenario fails the run.
// A provider could declare it and be told nothing.
func TestACapabilityThatGatesNothingFailsTheRun(t *testing.T) {
	output, err := runHelper(t, "TestHelperDeadCapabilitySuite")
	if err == nil {
		t.Fatalf("a suite with a capability no scenario carries passed:\n%s", output)
	}
	if !strings.Contains(output, "@ghost gates no canonical scenario") {
		t.Errorf("the failure does not name the capability:\n%s", output)
	}
}

// The printed results list every skip; nothing else may claim that everything
// applicable ran, least of all over a partial run.
func TestAPartialRunDoesNotSayEverythingRan(t *testing.T) {
	output, err := runHelper(t, "TestHelperGreenSuite/conformance/An_integer_flag_resolves_as_an_integer", "-test.v")
	if err == nil {
		t.Fatalf("a partial run passed:\n%s", output)
	}
	if strings.Contains(output, "every applicable scenario ran") {
		t.Errorf("a partial run says every applicable scenario ran:\n%s", output)
	}
}

func TestHelperPanickingStepsSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature("\n  Scenario: x\n    Given a stable provider\n"),
		WithSteps(func(*godog.ScenarioContext) { panic("the adopter's registration broke") }))
}

// The conformance result is printed when its phase ends, so that a panic in the
// adopter's own registration does not take it with it.
func TestAPanicInTheOwnTestsKeepsTheConformanceResult(t *testing.T) {
	output, err := runHelper(t, "TestHelperPanickingStepsSuite")
	if err == nil {
		t.Fatalf("a panicking suite passed:\n%s", output)
	}
	if v := verdict(t, output, "conformance"); v != "passed" {
		t.Errorf("conformance is %q, want passed", v)
	}
}

// The result names what failed, so that it can be read without the log above it.
func TestTheResultNamesTheFailedScenarios(t *testing.T) {
	output, err := runHelper(t, "TestHelperMixedSuite")
	if err == nil {
		t.Fatalf("a suite with a failing scenario passed:\n%s", output)
	}
	if want := "\ntck [helper]:   failed fails\n"; !strings.Contains(output, want) {
		t.Errorf("want %q in:\n%s", want, output)
	}
}
