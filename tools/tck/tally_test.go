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

var tallyLine = regexp.MustCompile(`tck \[helper\]: (\d+) scenario\(s\): (\d+) passed, (\d+) failed, (\d+) skipped`)

// tally returns the four numbers of the printed tally.
func tally(t *testing.T, output string) (total, passed, failed, skipped int) {
	t.Helper()

	m := tallyLine.FindStringSubmatch(output)
	if m == nil {
		t.Fatalf("the suite printed no tally:\n%s", output)
	}
	numbers := make([]int, 4)
	for i := range numbers {
		n, err := strconv.Atoi(m[i+1])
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

	total, passed, failed, skipped := tally(t, output)
	if passed == 0 || skipped == 0 || failed != 0 || total != passed+skipped {
		t.Errorf("tally is %d scenarios, %d passed, %d failed, %d skipped; want some passed, "+
			"some skipped and none failed", total, passed, failed, skipped)
	}

	want := "skipped A configuration change is signalled and applied: requires @events, " +
		"which this provider does not declare"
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

func TestTheTallyCountsFailedAndSelfSkippedScenarios(t *testing.T) {
	canonical, err := runHelper(t, "TestHelperGreenSuite")
	if err != nil {
		t.Fatalf("the helper suite failed: %v\n%s", err, canonical)
	}
	_, passed, _, skipped := tally(t, canonical)

	output, err := runHelper(t, "TestHelperMixedSuite")
	if err == nil {
		t.Fatalf("a suite with a failing scenario passed:\n%s", output)
	}

	_, mixedPassed, mixedFailed, mixedSkipped := tally(t, output)
	if mixedPassed != passed+1 || mixedFailed != 1 || mixedSkipped != skipped+1 {
		t.Errorf("with one passing, one failing and one self-skipping extension scenario the tally "+
			"is %d passed, %d failed, %d skipped; want %d, 1, %d",
			mixedPassed, mixedFailed, mixedSkipped, passed+1, skipped+1)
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
	output, err := runHelper(t, "TestHelperGreenSuite/An_integer_flag_resolves_as_an_integer")
	if err == nil {
		t.Fatalf("a suite that ran one canonical scenario passed:\n%s", output)
	}
	if !strings.Contains(output, "canonical scenario(s) did not run") {
		t.Errorf("the failure does not say the run was incomplete:\n%s", output)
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

// Only the capability gate may skip a canonical scenario.
func TestAHookThatSkipsACanonicalScenarioFailsTheRun(t *testing.T) {
	output, err := runHelper(t, "TestHelperHookSkippingSuite")
	if err == nil {
		t.Fatalf("a suite whose own hook skipped a canonical scenario passed:\n%s", output)
	}
	want := "An integer flag resolves as an integer: 0 of 1 ran (1 skipped by something other than the capability gate)"
	if !strings.Contains(output, want) {
		t.Errorf("want %q in:\n%s", want, output)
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
