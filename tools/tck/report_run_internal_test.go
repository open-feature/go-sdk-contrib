package tck

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	messages "github.com/cucumber/messages/go/v34"
)

// These tests run whole suites, as subprocesses, and read the report they leave:
// what it says has to agree with what the run printed and how it ended.

// reportedRun runs a helper suite with a report directory and returns its output,
// the directory and whether it failed.
func reportedRun(t *testing.T, helper string, args ...string) (output, dir string, failed bool) {
	t.Helper()
	dir = t.TempDir()
	t.Setenv(ReportDirEnv, dir)
	output, err := runHelper(t, helper, args...)
	return output, dir, err != nil
}

// streamEnvelopes reads the results a suite named "helper" left.
func streamEnvelopes(t *testing.T, dir, output string) []*messages.Envelope {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "helper.ndjson"))
	if err != nil {
		t.Fatalf("no results: %v\n%s", err, output)
	}
	var envelopes []*messages.Envelope
	decoder := json.NewDecoder(bytes.NewReader(data))
	for decoder.More() {
		envelope := &messages.Envelope{}
		if err := decoder.Decode(envelope); err != nil {
			t.Fatalf("the results are not Cucumber Messages: %v", err)
		}
		envelopes = append(envelopes, envelope)
	}
	return envelopes
}

func TestHelperPendingStepSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature("\n  Scenario: later\n    Given a vendor step that is pending\n"),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^a vendor step that is pending$`, func() error { return godog.ErrPending })
		}))
}

func TestHelperOwnSkipSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature("\n  Scenario: not here\n    Given a vendor step that passes\n    Then a vendor step that skips\n"+
			"\n  Scenario: here\n    Given a vendor step that passes\n"),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^a vendor step that passes$`, func() error { return nil })
			ctx.Step(`^a vendor step that skips$`, func() error { return godog.ErrSkip })
		}))
}

// The stream is one run of Cucumber Messages over both results: every id is its
// own, and every scenario's outcome is the one the suite counted, including a
// failure godog reports as a skip or a pass.
func TestTheStreamAgreesWithTheTallies(t *testing.T) {
	for _, helper := range []string{
		"TestHelperFailingBasicSuite",
		"TestHelperUndefinedStepSuite",
		"TestHelperStepHookSkips",
		"TestHelperScenarioHookSkips",
		"TestHelperScenarioHookReports",
		"TestHelperStepHookReports",
		"TestHelperPendingStepSuite",
		"TestHelperOwnSkipSuite",
	} {
		t.Run(helper, func(t *testing.T) {
			output, dir, _ := reportedRun(t, helper)

			ids := map[string]bool{}
			unique := func(id string) {
				if ids[id] {
					t.Errorf("the id %q is used twice", id)
				}
				ids[id] = true
			}
			worst := map[string]messages.TestStepResultStatus{}
			reasons := map[string]bool{}
			var runs, finished int
			success := true
			for _, envelope := range streamEnvelopes(t, dir, output) {
				switch {
				case envelope.Pickle != nil:
					unique(envelope.Pickle.Id)
				case envelope.TestCase != nil:
					unique(envelope.TestCase.Id)
				case envelope.TestCaseStarted != nil:
					unique(envelope.TestCaseStarted.Id)
					worst[envelope.TestCaseStarted.Id] = messages.TestStepResultStatus_UNKNOWN
				case envelope.TestStepFinished != nil:
					id := envelope.TestStepFinished.TestCaseStartedId
					result := envelope.TestStepFinished.TestStepResult
					if statusSeverity[result.Status] > statusSeverity[worst[id]] {
						worst[id] = result.Status
					}
					if result.Status == messages.TestStepResultStatus_SKIPPED && result.Message != "" {
						reasons[id] = true
					}
				case envelope.TestRunStarted != nil:
					runs++
				case envelope.TestRunFinished != nil:
					finished++
					success = envelope.TestRunFinished.Success
				}
			}
			if runs != 1 || finished != 1 {
				t.Errorf("the stream holds %d run starts and %d ends, want one of each", runs, finished)
			}

			var total, passed, failed, skipped int
			for _, result := range []string{"conformance", "own tests"} {
				if strings.Contains(output, "tck [helper]: own tests: none") && result == "own tests" {
					continue
				}
				n, p, f, s := tally(t, output, result)
				total, passed, failed, skipped = total+n, passed+p, failed+f, skipped+s
			}
			var gotPassed, gotFailed, gotSkipped int
			for id, status := range worst {
				if status == messages.TestStepResultStatus_SKIPPED && !reasons[id] {
					t.Errorf("a skipped scenario says nothing about why (%s)", id)
				}
				switch status {
				case messages.TestStepResultStatus_PASSED:
					gotPassed++
				case messages.TestStepResultStatus_SKIPPED:
					gotSkipped++
				default:
					gotFailed++
				}
			}
			if len(worst) != total || gotPassed != passed || gotFailed != failed || gotSkipped != skipped {
				t.Errorf("the stream has %d scenarios, %d passed, %d failed, %d skipped; the suite counted "+
					"%d, %d, %d, %d\n%s", len(worst), gotPassed, gotFailed, gotSkipped,
					total, passed, failed, skipped, output)
			}
			if success != (failed == 0) {
				t.Errorf("testRunFinished says success=%v with %d failed scenario(s)", success, failed)
			}
		})
	}
}
