package tck

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/cucumber/godog"
)

// WHY THE SUITE KEEPS ITS OWN TALLY
//
// godog has no skipped state for a scenario, only for a step. Its summary
// counts a scenario whose every step was skipped as passed, and the Go subtest
// is not marked skipped either, so "65 passed" can mean that 9 of them never
// ran. The tally below is counted from the steps and printed after godog's.

type scenarioOutcome int

const (
	outcomePassed scenarioOutcome = iota
	outcomeFailed
	outcomeSkipped
)

// scenarioResult is what became of one scenario that ran.
type scenarioResult struct {
	uri, name string
	outcome   scenarioOutcome

	// skip says why a skipped scenario was skipped.
	skip skipReason
}

// skipReason is why the suite refused a scenario. byGate marks the capability
// gate, as opposed to the adopter's own tag selection.
type skipReason struct {
	text   string
	byGate bool
}

// stepTrace follows the steps of one scenario. godog hands the after-scenario
// hook a nil error for a skipped scenario, so the steps are the only place a
// skip can be seen.
type stepTrace struct {
	failed, skipped bool
}

func (t *stepTrace) afterStep(
	ctx context.Context, _ *godog.Step, status godog.StepResultStatus, _ error,
) (context.Context, error) {
	switch status {
	case godog.StepPassed:
	case godog.StepSkipped:
		t.skipped = true
	default:
		t.failed = true
	}
	return ctx, nil
}

// recordResult notes the outcome of a scenario. It is registered as the last
// after-scenario hook, so that an error from any other hook counts.
func (r *runner) recordResult(trace *stepTrace) godog.AfterScenarioHook {
	return func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		r.mu.Lock()
		defer r.mu.Unlock()

		result := scenarioResult{uri: sc.Uri, name: sc.Name}
		switch {
		case trace.failed || (err != nil && !errors.Is(err, godog.ErrSkip)):
			result.outcome = outcomeFailed
		case trace.skipped || errors.Is(err, godog.ErrSkip):
			result.outcome = outcomeSkipped
			reason, recorded := r.skipReasons[sc.Id]
			if !recorded {
				reason.text = "skipped by a step or hook of the suite's own"
			}
			result.skip = reason
		}
		r.results = append(r.results, result)
		return ctx, nil
	}
}

// noteSkip records why the suite refused a scenario. The map is created on
// first use because tests build the runner as a struct literal.
func (r *runner) noteSkip(scenarioID string, reason skipReason) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.skipReasons == nil {
		r.skipReasons = map[string]skipReason{}
	}
	r.skipReasons[scenarioID] = reason
}

// printTally writes how many scenarios passed, failed and were skipped, and why
// each skipped one was.
//
// To standard output rather than to the test log, which a passing test shows
// only under -v. go test run over a list of packages still hides all output of
// a package that passes.
func (r *runner) printTally(out io.Writer) {
	r.mu.Lock()
	defer r.mu.Unlock()

	counts := map[scenarioOutcome]int{}
	// The rows of a Scenario Outline share a name, so equal lines are counted.
	var skipped []string
	times := map[string]int{}
	for _, result := range r.results {
		counts[result.outcome]++
		if result.outcome != outcomeSkipped {
			continue
		}
		line := fmt.Sprintf("%s: %s", result.name, result.skip.text)
		if times[line] == 0 {
			skipped = append(skipped, line)
		}
		times[line]++
	}

	var report strings.Builder
	fmt.Fprintf(&report, "tck [%s]: %d scenario(s): %d passed, %d failed, %d skipped\n",
		r.cfg.Name, len(r.results), counts[outcomePassed], counts[outcomeFailed], counts[outcomeSkipped])
	for _, line := range skipped {
		if n := times[line]; n > 1 {
			line = fmt.Sprintf("%s (%d times)", line, n)
		}
		fmt.Fprintf(&report, "tck [%s]:   skipped %s\n", r.cfg.Name, line)
	}
	_, _ = io.WriteString(out, report.String())
}
