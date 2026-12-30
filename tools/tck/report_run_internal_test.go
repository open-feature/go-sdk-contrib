package tck

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	messages "github.com/cucumber/messages/go/v34"
)

// These tests run whole suites, as subprocesses, and read the report they leave.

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

// The results are the canonical run, the one the conformance result is about:
// none of the adopter's scenarios, and the outcomes the suite counted.
func TestTheResultsAreTheCanonicalRun(t *testing.T) {
	for _, helper := range []string{"TestHelperFailingBasicSuite", "TestHelperUndefinedStepSuite"} {
		t.Run(helper, func(t *testing.T) {
			output, dir, _ := reportedRun(t, helper)

			pickles := 0
			worst := map[string]messages.TestStepResultStatus{}
			success := true
			for _, envelope := range streamEnvelopes(t, dir, output) {
				switch {
				case envelope.Pickle != nil:
					pickles++
					if !isCanonicalFeature(envelope.Pickle.Uri) {
						t.Errorf("the results hold %q from %s", envelope.Pickle.Name, envelope.Pickle.Uri)
					}
				case envelope.TestStepFinished != nil:
					id := envelope.TestStepFinished.TestCaseStartedId
					if s := envelope.TestStepFinished.TestStepResult.Status; statusSeverity[s] > statusSeverity[worst[id]] {
						worst[id] = s
					}
				case envelope.TestRunFinished != nil:
					success = envelope.TestRunFinished.Success
				}
			}

			counts := map[messages.TestStepResultStatus]int{}
			for _, status := range worst {
				counts[status]++
			}
			total, passed, failed, skipped := tally(t, output, "conformance")
			if pickles != total || len(worst) != total ||
				counts[messages.TestStepResultStatus_PASSED] != passed ||
				counts[messages.TestStepResultStatus_FAILED] != failed ||
				counts[messages.TestStepResultStatus_SKIPPED] != skipped {
				t.Errorf("the results have %d scenarios, %v; the suite counted %d: %d, %d, %d",
					pickles, counts, total, passed, failed, skipped)
			}
			if success != (failed == 0) {
				t.Errorf("testRunFinished says success=%v with %d failed scenario(s)", success, failed)
			}
		})
	}
}

func TestHelperPassingSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, passingStep())
}

// helperReport reads the report a suite named "helper" left.
func helperReport(t *testing.T, dir, output string) (conformanceReport, string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "helper.json"))
	if err != nil {
		t.Fatalf("no report: %v\n%s", err, output)
	}
	validateReport(t, data)
	var report conformanceReport
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("the report is not JSON: %v", err)
	}
	return report, string(data)
}

// The report states the conformance result, a failed one among them. Own tests
// fail the command and are not part of it.
func TestTheReportStatesTheConformanceResult(t *testing.T) {
	for _, tc := range []struct {
		helper, conformance string
		commandFails        bool
	}{
		{"TestHelperFailingBasicSuite", "failed", true},
		{"TestHelperUndefinedStepSuite", "passed", true},
		{"TestHelperBrokenFeatureSuite", "passed", true},
		{"TestHelperPassingSuite", "passed", false},
	} {
		t.Run(tc.helper, func(t *testing.T) {
			output, dir, failed := reportedRun(t, tc.helper)
			report, _ := helperReport(t, dir, output)

			if report.Conformance != tc.conformance {
				t.Errorf("conformance = %q, want %q", report.Conformance, tc.conformance)
			}
			if failed != tc.commandFails {
				t.Errorf("the command failed: %v, want %v\n%s", failed, tc.commandFails, output)
			}
		})
	}
}

func TestHelperReadsItsReportSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature("\n  Scenario: looks\n    Given the report is there\n"),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^the report is there$`, func(context.Context) error {
				_, err := os.Stat(filepath.Join(os.Getenv(ReportDirEnv), "helper.json"))
				return err
			})
		}))
}

// Nothing the own tests do can lose the report, or get into it.
func TestTheReportIsWrittenBeforeTheOwnTestsStart(t *testing.T) {
	output, _, failed := reportedRun(t, "TestHelperReadsItsReportSuite")
	if failed {
		t.Errorf("an own test found no report:\n%s", output)
	}
}

// No report for a partial run or one with no result, and none left over from an
// earlier run either, which a reader would take for this one's.
func TestNoReportForAPartialRunOrNoResult(t *testing.T) {
	for name, tc := range map[string]struct {
		helper string
		run    string
	}{
		"the backend never starts":          {helper: "TestHelperNoBackendSuite"},
		"a control skips the scenarios":     {helper: "TestHelperControlSkipsSuite"},
		"one canonical scenario selected":   {"TestHelperPassingSuite", "/conformance/An_unknown_flag"},
		"a factory fails the caller's test": {helper: "TestHelperFactoryFailsTheCallersTest"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv(ReportDirEnv, dir)
			for _, file := range []string{"helper.json", "helper.ndjson"} {
				if err := os.WriteFile(filepath.Join(dir, file), []byte("earlier"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			var args []string
			if tc.run != "" {
				args = []string{"-test.run=^" + tc.helper + "$" + tc.run}
			}
			output, err := runHelper(t, tc.helper, args...)
			if err == nil {
				t.Errorf("the run passed:\n%s", output)
			}
			left, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			if len(left) != 0 {
				t.Errorf("%d file(s) in the report directory, the first %q\n%s", len(left), left[0].Name(), output)
			}
		})
	}
}

// An outdated deviation, whose basic scenario passes, is left out of the report.
func TestTheReportLeavesOutdatedDeviationsOut(t *testing.T) {
	output, dir, _ := reportedRun(t, "TestHelperDeviationForAFailingScenarioSuite")
	report, _ := helperReport(t, dir, output)
	if len(report.KnownDeviations) != 1 || report.KnownDeviations[0].Scenario != "Resolve values" {
		t.Errorf("knownDeviations = %+v, want the failing scenario's alone", report.KnownDeviations)
	}
	if report.Conformance != "failed" {
		t.Errorf("conformance = %q with a deviation naming a failing scenario", report.Conformance)
	}

	output, dir, _ = reportedRun(t, "TestHelperStaleDeviationSuite")
	_, data := helperReport(t, dir, output)
	if strings.Contains(data, "knownDeviations") {
		t.Errorf("a deviation whose scenario passes is in the report:\n%s", data)
	}
}
