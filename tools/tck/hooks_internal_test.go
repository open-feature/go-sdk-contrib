package tck

import (
	"context"
	"errors"
	"testing"

	"github.com/cucumber/godog"
)

// failingScenario is an extension scenario that fails, followed by a step, so
// that a hook gets to act both on the failing step and after it.
const failingScenario = `
  Scenario: fails
    Given a vendor step that fails
    Then a vendor step that passes
`

// hookedSuite runs the failing scenario with a hook of the adopter's.
func hookedSuite(t *testing.T, hook func(*godog.ScenarioContext)) {
	t.Helper()

	inMemorySuite(t,
		vendorFeature(failingScenario),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^a vendor step that fails$`, func() error { return errors.New("no") })
			ctx.Step(`^a vendor step that passes$`, func() error { return nil })
			hook(ctx)
		}),
	)
}

func TestHelperStepHookSkips(t *testing.T) {
	onlyAsHelper(t)
	hookedSuite(t, func(ctx *godog.ScenarioContext) {
		ctx.StepContext().After(func(ctx context.Context, _ *godog.Step, status godog.StepResultStatus, _ error) (context.Context, error) {
			if status == godog.StepFailed {
				return ctx, godog.ErrSkip
			}
			return ctx, nil
		})
	})
}

func TestHelperScenarioHookSkips(t *testing.T) {
	onlyAsHelper(t)
	hookedSuite(t, func(ctx *godog.ScenarioContext) {
		ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
			if err != nil {
				return ctx, godog.ErrSkip
			}
			return ctx, nil
		})
	})
}

// godog treats a scenario as skipped, and the run as green, once any error of
// it is ErrSkip — including one a hook adds to a failure. A failure stays one.
func TestAHookCannotTurnAFailureIntoAGreenRun(t *testing.T) {
	for _, helper := range []string{
		"TestHelperStepHookSkips",
		"TestHelperScenarioHookSkips",
	} {
		t.Run(helper, func(t *testing.T) {
			output, err := runHelper(t, helper)
			if _, _, failed, _ := tally(t, output); failed != 1 {
				t.Errorf("the tally counts %d failed scenarios, want 1", failed)
			}
			if err == nil {
				t.Fatal("the run passed although a scenario failed")
			}
		})
	}
}
