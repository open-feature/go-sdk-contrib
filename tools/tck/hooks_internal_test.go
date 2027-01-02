package tck

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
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
			if _, _, failed, _ := tally(t, output, "own tests"); failed != 1 {
				t.Errorf("the tally counts %d failed scenarios, want 1", failed)
			}
			if err == nil {
				t.Fatal("the run passed although a scenario failed")
			}
		})
	}
}

func TestHelperAfterHookUsesTheProvider(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature("\n  Scenario: asks\n    Given a stable provider\n"),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
				if sc.Name != "asks" {
					return ctx, nil
				}
				client, err := ClientFromContext(ctx)
				if err != nil {
					return ctx, err
				}
				value, err := client.StringValue(ctx, "string-flag", "fallback", openfeature.EvaluationContext{})
				if err != nil || value != "hi" {
					return ctx, fmt.Errorf("the after hook got %q, %v from the provider under test", value, err)
				}
				return ctx, nil
			})
		}),
	)
}

// An adopter's after-scenario hook still reaches the provider under test; it is
// replaced only afterwards.
func TestAnAfterHookStillSeesTheProvider(t *testing.T) {
	output, err := runHelper(t, "TestHelperAfterHookUsesTheProvider")
	if err != nil {
		t.Fatalf("the adopter's hook found the provider gone:\n%s", output)
	}
}

// reportingSuite has one extension scenario that passes, and a hook that reports
// a failure on godog's testing handle.
func reportingSuite(t *testing.T, hook func(*godog.ScenarioContext)) {
	t.Helper()

	inMemorySuite(t,
		vendorFeature("\n  Scenario: passes\n    Given a vendor step that passes\n"),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^a vendor step that passes$`, func() error { return nil })
			hook(ctx)
		}),
	)
}

func TestHelperScenarioHookReports(t *testing.T) {
	onlyAsHelper(t)
	reportingSuite(t, func(ctx *godog.ScenarioContext) {
		ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
			godog.T(ctx).Errorf("the scenario hook's check failed")
			return ctx, nil
		})
	})
}

func TestHelperStepHookReports(t *testing.T) {
	onlyAsHelper(t)
	reportingSuite(t, func(ctx *godog.ScenarioContext) {
		ctx.StepContext().After(func(ctx context.Context, _ *godog.Step, _ godog.StepResultStatus, _ error) (context.Context, error) {
			godog.T(ctx).Errorf("the step hook's check failed")
			return ctx, nil
		})
	})
}

// godog reads a failure reported on godog.T only after a step, so one a hook
// reports at a scenario's last step was dropped.
func TestAHookThatReportsOnGodogTFailsTheOwnTests(t *testing.T) {
	for _, helper := range []string{"TestHelperScenarioHookReports", "TestHelperStepHookReports"} {
		t.Run(helper, func(t *testing.T) {
			output, err := runHelper(t, helper)
			if err == nil {
				t.Fatalf("the run passed although a hook reported a failure:\n%s", output)
			}
			if v := verdict(t, output, "own tests"); v != "failed" {
				t.Errorf("own tests are %q, want failed", v)
			}
		})
	}
}

// joinedSuite has one extension scenario that passes, and two hooks: one that
// fails and one that answers with ErrSkip.
func joinedSuite(t *testing.T, hooks func(ctx *godog.ScenarioContext, fail, skip error)) {
	t.Helper()

	inMemorySuite(t,
		vendorFeature("\n  Scenario: joined\n    Given a vendor step that passes\n    And a vendor step that passes\n"),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^a vendor step that passes$`, func() error { return nil })
			hooks(ctx, errors.New("the hook's own check failed"), godog.ErrSkip)
		}),
	)
}

func TestHelperJoinedBeforeHooks(t *testing.T) {
	onlyAsHelper(t)
	joinedSuite(t, func(ctx *godog.ScenarioContext, fail, skip error) {
		for _, err := range []error{fail, skip} {
			ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) { return ctx, err })
		}
	})
}

func TestHelperJoinedBeforeStepHooks(t *testing.T) {
	onlyAsHelper(t)
	joinedSuite(t, func(ctx *godog.ScenarioContext, fail, skip error) {
		for _, err := range []error{fail, skip} {
			ctx.StepContext().Before(func(ctx context.Context, _ *godog.Step) (context.Context, error) {
				return ctx, err
			})
		}
	})
}

func TestHelperJoinedAfterStepHooks(t *testing.T) {
	onlyAsHelper(t)
	joinedSuite(t, func(ctx *godog.ScenarioContext, fail, skip error) {
		for _, err := range []error{fail, skip} {
			ctx.StepContext().After(func(ctx context.Context, _ *godog.Step, _ godog.StepResultStatus, _ error) (context.Context, error) {
				return ctx, err
			})
		}
	})
}

func TestHelperJoinedAfterHooks(t *testing.T) {
	onlyAsHelper(t)
	joinedSuite(t, func(ctx *godog.ScenarioContext, fail, skip error) {
		for _, err := range []error{fail, skip} {
			ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) { return ctx, err })
		}
	})
}

// godog joins the errors of hooks and calls the whole a skip if any part is one.
// A failure among them is a failure.
func TestAFailureJoinedWithASkipStaysAFailure(t *testing.T) {
	for _, helper := range []string{
		"TestHelperJoinedBeforeHooks", "TestHelperJoinedBeforeStepHooks",
		"TestHelperJoinedAfterStepHooks", "TestHelperJoinedAfterHooks",
	} {
		t.Run(helper, func(t *testing.T) {
			output, err := runHelper(t, helper)
			if _, _, failed, _ := tally(t, output, "own tests"); failed != 1 {
				t.Errorf("the tally counts %d failed scenarios, want 1", failed)
			}
			if err == nil {
				t.Fatal("the run passed although a hook failed")
			}
		})
	}
}

func TestWhatIsMoreThanASkip(t *testing.T) {
	boom := errors.New("boom")
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{nil, false},
		{godog.ErrSkip, false},
		{fmt.Errorf("before scenario hook failed: %w", fmt.Errorf("%w: not claimed", godog.ErrSkip)), false},
		{errors.Join(godog.ErrSkip, godog.ErrSkip), false},
		{boom, true},
		{errors.Join(godog.ErrSkip, boom), true},
		{fmt.Errorf("step error: %w", errors.Join(boom, godog.ErrSkip)), true},
		{fmt.Errorf("%w and %w", godog.ErrSkip, boom), true},
	} {
		if got := moreThanASkip(tc.err); got != tc.want {
			t.Errorf("moreThanASkip(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}
