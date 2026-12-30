package tck

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// Self-tests that a wrong run is red, and which of the two results says so.

// wrongStringProvider resolves every string flag to the wrong value.
type wrongStringProvider struct{ memprovider.InMemoryProvider }

func (p *wrongStringProvider) StringEvaluation(ctx context.Context, flag, defaultValue string,
	flat openfeature.FlattenedContext,
) openfeature.StringResolutionDetail {
	resolution := p.InMemoryProvider.StringEvaluation(ctx, flag, defaultValue, flat)
	resolution.Value = "wrong"
	return resolution
}

func TestHelperFailingBasicSuite(t *testing.T) {
	onlyAsHelper(t)
	Run(t,
		WithName("helper"),
		WithControl(plainMemoryControl{}),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			flags, err := CanonicalFlagSet()
			if err != nil {
				return nil, err
			}
			return &wrongStringProvider{InMemoryProvider: *memprovider.NewInMemoryProvider(flags)}, nil
		}),
	)
}

func TestHelperClaimedButFailingSuite(t *testing.T) {
	onlyAsHelper(t)
	// memprovider evaluates no targeting rules.
	inMemorySuite(t, WithCapabilities(Targeting))
}

func TestHelperUndefinedStepSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, vendorFeature("\n  Scenario: undefined\n    Given a step nobody defined\n"))
}

func TestHelperBrokenFeatureSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithFeatures(fstest.MapFS{
		"broken.feature": {Data: []byte("Feature: vendor\n  Scenario: x\n    Given y\n  Nonsense\n| |\n")},
	}))
}

func TestHelperEmptyFeatureSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithFeatures(fstest.MapFS{"README.md": {Data: []byte("nothing\n")}}))
}

// An adopter's step that matches canonical wording.
func TestHelperShadowingStepSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithSteps(func(ctx *godog.ScenarioContext) {
		ctx.Step(`^the resolved details value should be "([^"]*)"$`, func(string) error {
			return errors.New("the adopter's step ran")
		})
	}))
}

func TestAFailingBasicScenarioFailsTheConformanceResult(t *testing.T) {
	output, err := runHelper(t, "TestHelperFailingBasicSuite")
	if err == nil || verdict(t, output, "conformance") != "failed" {
		t.Errorf("a failing basic scenario did not fail the conformance result: %v\n%s", err, output)
	}
}

func TestAFailingClaimedCapabilityFailsTheConformanceResult(t *testing.T) {
	output, err := runHelper(t, "TestHelperClaimedButFailingSuite")
	if err == nil || verdict(t, output, "conformance") != "failed" {
		t.Errorf("a claimed capability with failing scenarios did not fail the run: %v\n%s", err, output)
	}

	unclaimed, err := runHelper(t, "TestHelperGreenSuite")
	if err != nil {
		t.Fatalf("the same provider without the claim failed: %v\n%s", err, unclaimed)
	}
	if !strings.Contains(unclaimed, "skipped A matching evaluation context resolves the targeted variant: not claimed: @targeting") {
		t.Errorf("the unclaimed scenario is not reported as not claimed:\n%s", unclaimed)
	}
}

func TestAWrongOwnTestFailsTheOwnTestsOnly(t *testing.T) {
	for _, tc := range []struct{ helper, want string }{
		{"TestHelperUndefinedStepSuite", "step is undefined"},
		{"TestHelperBrokenFeatureSuite", "could not be loaded"},
		{"TestHelperEmptyFeatureSuite", "no .feature file"},
	} {
		t.Run(tc.helper, func(t *testing.T) {
			output, err := runHelper(t, tc.helper)
			if err == nil {
				t.Fatalf("the run passed:\n%s", output)
			}
			if !strings.Contains(output, tc.want) {
				t.Errorf("the output does not say %q:\n%s", tc.want, output)
			}
			if v := verdict(t, output, "conformance"); v != "passed" {
				t.Errorf("conformance is %q: the canonical scenarios have to run regardless", v)
			}
			if v := verdict(t, output, "own tests"); v != "failed" {
				t.Errorf("own tests are %q, want failed", v)
			}
		})
	}
}

func TestAnAdoptersStepCannotChangeACanonicalOne(t *testing.T) {
	output, err := runHelper(t, "TestHelperShadowingStepSuite")
	if err != nil {
		t.Errorf("an adopter's step reached the canonical scenarios: %v\n%s", err, output)
	}
}

func TestHelperClaimsSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		WithCapabilities(Variants),
		WithKnownDeviations(TrackedDeviation(Lifecycle, "https://example.invalid/7", "Init never fails")),
	)
}

// The result is always shown with its claims and the type of backend control,
// on a green run too.
func TestTheResultListsTheClaimsAndTheControl(t *testing.T) {
	output, err := runHelper(t, "TestHelperClaimsSuite")
	if err != nil {
		t.Fatalf("the helper suite failed: %v\n%s", err, output)
	}
	for _, want := range []string{
		"tck [helper]: claimed: @variants\n",
		"tck [helper]: not claimed: @events, @lifecycle (a MUST behind it: requirements 2.8.2 and 2.8.3), ",
		"@object (a MUST behind it: requirement 2.2.2.1)",
		"@unavailable (a MUST behind it: requirement 2.8.3)",
		"tck [helper]: not expressible in Go: none\n",
		"tck [helper]: backend control: in-process, the Go SDK's memprovider.InMemoryProvider",
		"tck [helper]: known deviation: @lifecycle: Init never fails (https://example.invalid/7)\n",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("want %q in:\n%s", want, output)
		}
	}
	if strings.Contains(output, "@caching") {
		t.Errorf("a reserved capability is listed, although no provider can claim it:\n%s", output)
	}
}

func TestACapabilityGoCannotExpressIsListedAsSuch(t *testing.T) {
	withInexpressible(t, LargeIntegers, "the accessor is too narrow")

	var lines strings.Builder
	writeClaims(&lines, "x", capabilitySet{})
	if want := "tck [x]: not expressible in Go: @large-integers\n"; !strings.Contains(lines.String(), want) {
		t.Errorf("want %q in:\n%s", want, lines.String())
	}
	if strings.Contains(lines.String(), "not claimed: @large-integers") || strings.Contains(lines.String(), ", @large-integers") {
		t.Errorf("an inexpressible capability is listed as not claimed:\n%s", lines.String())
	}
}

// The same deviations on a provider that passes the basics and on one whose
// string flags are wrong. "Resolve values" has a row per type.
func stringDeviations() Option {
	return WithKnownDeviations(
		KnownDeviation{Scenario: "Resolve values", Summary: "string values are wrong"},
		KnownDeviation{Scenario: "An integer flag resolves as an integer", Summary: "integers are wrong"},
	)
}

func TestHelperStaleDeviationSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, stringDeviations())
}

func TestHelperDeviationForAFailingScenarioSuite(t *testing.T) {
	onlyAsHelper(t)
	Run(t,
		WithName("helper"),
		WithControl(plainMemoryControl{}),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			flags, err := CanonicalFlagSet()
			if err != nil {
				return nil, err
			}
			return &wrongStringProvider{InMemoryProvider: *memprovider.NewInMemoryProvider(flags)}, nil
		}),
		stringDeviations(),
	)
}

// A deviation whose basic scenario passes is out of date: it is warned about
// and left out, and changes nothing else.
func TestADeviationWhoseScenarioPassesIsWarnedAbout(t *testing.T) {
	output, err := runHelper(t, "TestHelperStaleDeviationSuite")
	if err != nil {
		t.Fatalf("an out-of-date deviation failed the run: %v\n%s", err, output)
	}
	for _, name := range []string{"Resolve values", "An integer flag resolves as an integer"} {
		want := `tck [helper]: WARNING: the basic scenario "` + name + `" passed, so remove the known deviation that names it`
		if !strings.Contains(output, want) {
			t.Errorf("want %q in:\n%s", want, output)
		}
		if strings.Contains(output, `known deviation: "`+name+`"`) {
			t.Errorf("the out-of-date entry for %q is still listed:\n%s", name, output)
		}
	}
}

func TestADeviationWhoseScenarioFailsStaysAndChangesNothing(t *testing.T) {
	output, err := runHelper(t, "TestHelperDeviationForAFailingScenarioSuite")
	if err == nil || verdict(t, output, "conformance") != "failed" {
		t.Fatalf("a known deviation turned a failing basic scenario into a pass: %v\n%s", err, output)
	}
	// One row of "Resolve values" fails, the others pass: the entry stays.
	if !strings.Contains(output, `tck [helper]: known deviation: "Resolve values": string values are wrong`) {
		t.Errorf("the entry for the failing scenario is not listed:\n%s", output)
	}
	if strings.Contains(output, `WARNING: the basic scenario "Resolve values"`) {
		t.Errorf("warned about a scenario that failed:\n%s", output)
	}
	if !strings.Contains(output, `WARNING: the basic scenario "An integer flag resolves as an integer"`) {
		t.Errorf("no warning for the scenario that passed:\n%s", output)
	}
}
