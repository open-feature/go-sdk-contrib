package tck

import (
	"context"
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

// Without a feature file no own tests run, so nothing else would ever register
// the adopter's steps, and a definition that cannot be registered would pass.

func TestHelperBrokenExpressionSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithSteps(func(ctx *godog.ScenarioContext) { ctx.Step(`(`, func() {}) }))
}

func TestHelperBrokenHandlerSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithSteps(func(ctx *godog.ScenarioContext) { ctx.Step(`^x$`, "no function") }))
}

func TestHelperSoundStepsWithoutFeaturesSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithSteps(func(ctx *godog.ScenarioContext) {
		ctx.Step(`^x$`, func() {})
		// The check runs no scenario, so no hook of the adopter's either.
		ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
			t.Error("the adopter's hook ran")
			return ctx, nil
		})
	}))
}

func TestABrokenStepDefinitionWithoutAFeatureGivesNoResult(t *testing.T) {
	for _, helper := range []string{"TestHelperBrokenExpressionSuite", "TestHelperBrokenHandlerSuite"} {
		t.Run(helper, func(t *testing.T) {
			output, err := runHelper(t, helper)
			if err == nil {
				t.Fatalf("a suite with a broken step definition passed:\n%s", output)
			}
			if !strings.Contains(output, "tck [helper]: no result: invalid configuration: tck.WithSteps") ||
				tallyLine.MatchString(output) {
				t.Errorf("the output does not say there is no result:\n%s", output)
			}
		})
	}
}

func TestSoundStepsWithoutAFeaturePass(t *testing.T) {
	output, err := runHelper(t, "TestHelperSoundStepsWithoutFeaturesSuite")
	if err != nil || verdict(t, output, "conformance") != "passed" || !strings.Contains(output, "own tests: none") {
		t.Errorf("steps without a feature file changed the run: %v\n%s", err, output)
	}
}
