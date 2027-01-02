package tck

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/go-sdk/openfeature/memprovider"
)

// A step, a factory or a control of the adopter's can hold the test that called
// Run and fail it. The command then fails although no scenario did, and a result
// saying passed would contradict it.

func TestHelperFactoryFailsTheCallersTest(t *testing.T) {
	onlyAsHelper(t)
	var once sync.Once
	inMemorySuite(t,
		vendorFeature("\n  Scenario: asks\n    Given a vendor step that passes\n"), passingStep(),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			once.Do(func() { t.Error("the factory's own check failed") })
			flags, err := CanonicalFlagSet()
			if err != nil {
				return nil, err
			}
			return memprovider.NewInMemoryProvider(flags), nil
		}))
}

func TestHelperStepFailsTheCallersTest(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature("\n  Scenario: asks\n    Given a step that fails the caller's test\n"),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^a step that fails the caller's test$`, func() { t.Error("the step's own check failed") })
		}))
}

func TestAFailureOfTheCallersTestIsNotAPass(t *testing.T) {
	for _, tc := range []struct{ helper, conformance, ownTests string }{
		{"TestHelperFactoryFailsTheCallersTest", "no result", "passed"},
		{"TestHelperStepFailsTheCallersTest", "passed", "no result"},
	} {
		t.Run(tc.helper, func(t *testing.T) {
			output, err := runHelper(t, tc.helper)
			if err == nil {
				t.Fatalf("the command passed:\n%s", output)
			}
			if got := verdict(t, output, "conformance"); got != tc.conformance {
				t.Errorf("conformance: %s, want %s\n%s", got, tc.conformance, output)
			}
			if got := verdict(t, output, "own tests"); got != tc.ownTests {
				t.Errorf("own tests: %s, want %s\n%s", got, tc.ownTests, output)
			}
			if !strings.Contains(output, "no result: the test that called tck.Run was failed") {
				t.Errorf("the output does not say why:\n%s", output)
			}
		})
	}
}
