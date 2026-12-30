package tck

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"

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
	// id is the pickle's, which is only unique within one run.
	id        string
	uri, name string
	outcome   scenarioOutcome

	// skip says why a skipped scenario was skipped.
	skip skipReason

	// hidden marks a failed scenario that godog does not count as failed, so
	// the run has to be failed for it here.
	hidden bool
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

	// reported is set once godog holds an error of this scenario that fails
	// the run, and at is the scenario's place in the results, counted from 1.
	reported bool
	at       int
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

// afterAllStepHooks is registered after every other step hook, so that it sees
// their errors. godog passes a step hook's error on to the after-scenario hooks
// only when the step is the one they run at.
func (t *stepTrace) afterAllStepHooks(
	ctx context.Context, _ *godog.Step, _ godog.StepResultStatus, err error,
) (context.Context, error) {
	t.failed = t.failed || moreThanASkip(err)
	return ctx, nil
}

// recordResult notes the outcome of a scenario. It is registered as the last
// after-scenario hook, so that it sees what every other hook did.
//
// A failure stays one. godog treats a scenario as skipped, and the run as
// green, once ErrSkip is among its errors, even one a hook added to a failing
// step; and it can run the after-scenario hooks a second time for such a
// scenario. So a scenario keeps one result, and a failure godog does not report
// is marked for Run to report.
func (r *runner) recordResult(trace *stepTrace) godog.AfterScenarioHook {
	return func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		r.mu.Lock()
		defer r.mu.Unlock()

		// godog counts the scenario as failed unless a skip is anywhere in its
		// error; a failure next to one has to be found and reported here.
		trace.reported = trace.reported || (err != nil && !errors.Is(err, godog.ErrSkip))
		trace.failed = trace.failed || moreThanASkip(err) || reportedOnT(ctx)

		result := scenarioResult{id: sc.Id, uri: sc.Uri, name: sc.Name}
		switch {
		case trace.failed:
			result.outcome = outcomeFailed
			result.hidden = !trace.reported
		case trace.skipped || errors.Is(err, godog.ErrSkip):
			result.outcome = outcomeSkipped
			reason, recorded := r.current().skipReasons[sc.Id]
			if !recorded {
				reason.text = "skipped by a step or hook of the suite's own"
			}
			result.skip = reason
		}

		current := r.current()
		if trace.at == 0 {
			current.results = append(current.results, result)
			trace.at = len(current.results)
		} else {
			current.results[trace.at-1] = result
		}
		return ctx, nil
	}
}

// godogFailedField is the field godog keeps a failure reported on godog.T in. A
// variable only so that a test can make the check of it fail.
var godogFailedField = "failed"

// reportedOnT reports whether something has failed the scenario on godog.T.
//
// godog reads that only right after a step, so a hook reporting at a scenario's
// last step is otherwise dropped, and godog.TestingT offers no way to ask. It is
// read from godog's own field, which checkGodog verifies before anything runs.
func reportedOnT(ctx context.Context) bool {
	t := reflect.ValueOf(godog.T(ctx))
	if t.Kind() != reflect.Pointer || t.IsNil() || t.Elem().Kind() != reflect.Struct {
		return false
	}
	failed := t.Elem().FieldByName(godogFailedField)
	return failed.Kind() == reflect.Bool && failed.Bool()
}

// checkHiddenFailures fails the phase for every scenario that failed without
// godog counting it.
func (r *runner) checkHiddenFailures(t *testing.T) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, result := range r.current().results {
		if result.hidden {
			t.Errorf("tck [%s]: %q failed, although godog counts it as passed or skipped: a step "+
				"or hook answered the failure with godog.ErrSkip, or reported it on godog.T where godog no "+
				"longer looks. A failure stays a failure",
				r.cfg.Name, result.name)
		}
	}
}

// noteSkip records why the suite refused a scenario. The map is created on
// first use because tests build the runner as a struct literal.
func (r *runner) noteSkip(scenarioID string, reason skipReason) {
	r.mu.Lock()
	defer r.mu.Unlock()
	current := r.current()
	if current.skipReasons == nil {
		current.skipReasons = map[string]skipReason{}
	}
	current.skipReasons[scenarioID] = reason
}

// printConformance writes the claims and the backend control, then the
// conformance result with its tally and the reason for each scenario it
// skipped.
//
// To standard output rather than to the test log, which a passing test shows
// only under -v. go test run over a list of packages still hides all output of
// a package that passes, so the suite is run with -v.
func (r *runner) printConformance(out io.Writer, conformance *phase) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// A newline first, here and for the own tests: a provider's unfinished log
	// line would otherwise swallow the start of the block.
	var report strings.Builder
	report.WriteString("\n")
	r.writeContext(&report, conformance.results)
	r.writeResult(&report, conformance)
	_, _ = io.WriteString(out, report.String())
}

// printOwnTests writes the own tests' result the same way; own is nil when the
// adopter has none.
func (r *runner) printOwnTests(out io.Writer, own *phase) {
	r.mu.Lock()
	defer r.mu.Unlock()

	var report strings.Builder
	report.WriteString("\n")
	if own == nil {
		fmt.Fprintf(&report, "tck [%s]: own tests: none\n", r.cfg.Name)
	} else {
		r.writeResult(&report, own)
	}
	_, _ = io.WriteString(out, report.String())
}

func (r *runner) writeResult(report *strings.Builder, p *phase) {
	verdict := "failed"
	switch {
	case !p.ran, p.outside:
		verdict = "no result"
	case p.passed:
		verdict = "passed"
	}

	counts := map[scenarioOutcome]int{}
	// The rows of a Scenario Outline share a name, so equal lines are counted.
	var listed []string
	times := map[string]int{}
	for _, result := range p.results {
		counts[result.outcome]++
		var line string
		switch result.outcome {
		case outcomeFailed:
			line = "failed " + result.name
		case outcomeSkipped:
			line = fmt.Sprintf("skipped %s: %s", result.name, result.skip.text)
		default:
			continue
		}
		if times[line] == 0 {
			listed = append(listed, line)
		}
		times[line]++
	}

	fmt.Fprintf(report, "tck [%s]: %s: %s, %d scenario(s): %d passed, %d failed, %d skipped\n",
		r.cfg.Name, p.name, verdict, len(p.results),
		counts[outcomePassed], counts[outcomeFailed], counts[outcomeSkipped])
	if p.outside {
		fmt.Fprintf(report, "tck [%s]:   no result: the test that called tck.Run was failed while these "+
			"scenarios ran, outside them, by a step, factory or control that reports on that test\n",
			r.cfg.Name)
	}
	for _, line := range listed {
		if n := times[line]; n > 1 {
			line = fmt.Sprintf("%s (%d times)", line, n)
		}
		fmt.Fprintf(report, "tck [%s]:   %s\n", r.cfg.Name, line)
	}
}

// moreThanASkip reports whether an error holds anything besides ErrSkip.
//
// godog joins the errors of a scenario's hooks into one, and errors.Is finds
// ErrSkip in the whole as soon as one part is a skip. So each part is looked at:
// any that is not a skip is a failure.
func moreThanASkip(err error) bool {
	switch joined := err.(type) {
	case nil:
		return false
	case interface{ Unwrap() []error }:
		return slices.ContainsFunc(joined.Unwrap(), moreThanASkip)
	case interface{ Unwrap() error }:
		if inner := joined.Unwrap(); inner != nil {
			return moreThanASkip(inner)
		}
	}
	return !errors.Is(err, godog.ErrSkip)
}
