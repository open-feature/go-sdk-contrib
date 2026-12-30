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
