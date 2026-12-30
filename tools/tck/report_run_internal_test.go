package tck

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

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
	return envelopesOf(t, data)
}

func envelopesOf(t *testing.T, data []byte) []*messages.Envelope {
	t.Helper()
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

// An exclude tag that takes part of one file and all of another, and one that
// takes everything.
func excludingSuite(t *testing.T, files fstest.MapFS) {
	inMemorySuite(t, WithFeatures(files), passingStep(), WithExcludeTags("@parked"))
}

var (
	partlyParked = &fstest.MapFile{Data: []byte("Feature: partly\n" +
		"  Scenario: kept\n    Given a vendor step that passes\n" +
		"  @parked\n  Scenario: parked\n    Given a vendor step that passes\n")}
	whollyParked = &fstest.MapFile{Data: []byte("@parked\nFeature: wholly\n" +
		"  Scenario: gone\n    Given a vendor step that passes\n")}
)

func TestHelperExcludingSomeSuite(t *testing.T) {
	onlyAsHelper(t)
	excludingSuite(t, fstest.MapFS{"partly.feature": partlyParked, "wholly.feature": whollyParked})
}

func TestHelperExcludingAllSuite(t *testing.T) {
	onlyAsHelper(t)
	excludingSuite(t, fstest.MapFS{"wholly.feature": whollyParked})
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
		"TestHelperExcludingSomeSuite",
		"TestHelperExcludingAllSuite",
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

func TestHelperStepsOnlySuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, passingStep())
}

func TestHelperTwoOwnScenariosSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, vendorFeature(`
  Scenario: first
    Given a vendor step that passes

  Scenario: second
    Given a vendor step that passes
`), passingStep())
}

func TestHelperCallerFailedBeforeRunSuite(t *testing.T) {
	onlyAsHelper(t)
	t.Error("the suite's own setup check failed")
	inMemorySuite(t)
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

// The report states the two results the command reached, a failed one among
// them, and has no own tests where the suite configures none.
func TestTheReportStatesTheVerdict(t *testing.T) {
	for _, tc := range []struct{ helper, conformance, ownTests string }{
		{"TestHelperFailingBasicSuite", "failed", ""},
		{"TestHelperUndefinedStepSuite", "passed", "failed"},
		{"TestHelperBrokenFeatureSuite", "passed", "failed"},
		{"TestHelperEmptyFeatureSuite", "passed", "failed"},
		{"TestHelperAfterHookUsesTheProvider", "passed", "passed"},
		// TestHelperEmptyFeatureSuite above has WithFeatures and no feature
		// file, which fails the own tests; steps alone test nothing.
		{"TestHelperStepsOnlySuite", "passed", ""},
	} {
		t.Run(tc.helper, func(t *testing.T) {
			output, dir, failed := reportedRun(t, tc.helper)
			report, data := helperReport(t, dir, output)

			if report.Verdict.Conformance != tc.conformance || report.Verdict.OwnTests != tc.ownTests {
				t.Errorf("verdict = %+v, want conformance %q and own tests %q",
					report.Verdict, tc.conformance, tc.ownTests)
			}
			if tc.ownTests == "" && strings.Contains(data, "ownTests") {
				t.Errorf("a suite without own tests states a result for them:\n%s", data)
			}
			if want := tc.conformance == "failed" || tc.ownTests == "failed"; failed != want {
				t.Errorf("the command failed: %v, want %v\n%s", failed, want, output)
			}
		})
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
		"one canonical scenario selected":   {"TestHelperStepsOnlySuite", "/conformance/An_unknown_flag"},
		"the own tests left out":            {"TestHelperTwoOwnScenariosSuite", "/conformance"},
		"a factory fails the caller's test": {helper: "TestHelperFactoryFailsTheCallersTest"},
		"a step fails the caller's test":    {helper: "TestHelperStepFailsTheCallersTest"},
		"the caller's test failed earlier":  {helper: "TestHelperCallerFailedBeforeRunSuite"},
		"one own scenario left out": {
			"TestHelperTwoOwnScenariosSuite", "/conformance|^TestHelperTwoOwnScenariosSuite$/own_tests/first",
		},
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
	if report.Verdict.Conformance != "failed" {
		t.Errorf("verdict = %+v with a deviation naming a failing scenario", report.Verdict)
	}

	output, dir, _ = reportedRun(t, "TestHelperStaleDeviationSuite")
	_, data := helperReport(t, dir, output)
	if strings.Contains(data, "knownDeviations") {
		t.Errorf("a deviation whose scenario passes is in the report:\n%s", data)
	}
}

// "a/b" and "a-b" both write a-b.json.
func TestHelperTwoTestsOneFileSuite(t *testing.T) {
	onlyAsHelper(t)
	t.Run("first", func(t *testing.T) { inMemorySuite(t, WithName("a/b")) })
	t.Run("second", func(t *testing.T) { inMemorySuite(t, WithName("a-b")) })
}

func TestHelperOneTestOneFileTwiceSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t)
	inMemorySuite(t)
}

func TestTwoSuitesDoNotShareAReportFile(t *testing.T) {
	for _, tc := range []struct{ helper, file string }{
		{"TestHelperTwoTestsOneFileSuite", "a-b"},
		{"TestHelperOneTestOneFileTwiceSuite", "helper"},
	} {
		t.Run(tc.helper, func(t *testing.T) {
			output, dir, failed := reportedRun(t, tc.helper)
			if !failed || !strings.Contains(output, "no result: another suite of this test binary writes") {
				t.Errorf("the second suite was not refused:\n%s", output)
			}
			// The first one's report stays: the second neither removes nor replaces it.
			if _, err := os.Stat(filepath.Join(dir, tc.file+".json")); err != nil {
				t.Errorf("the first suite's report: %v\n%s", err, output)
			}
		})
	}
}

// A rerun of the same test is the same suite, not a second one.
func TestARepeatedRunMayWriteItsReportAgain(t *testing.T) {
	output, dir, failed := reportedRun(t, "TestHelperStepsOnlySuite", "-test.count=2")
	if failed {
		t.Fatalf("the second run of one test was refused:\n%s", output)
	}
	helperReport(t, dir, output)
}

// Makes the envelope's place a directory with something in it while the run is
// going, so that the results can be written and the envelope cannot.
func TestHelperUnwritableEnvelopeSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		vendorFeature("\n  Scenario: blocks\n    Given the envelope cannot be written\n"),
		WithSteps(func(ctx *godog.ScenarioContext) {
			ctx.Step(`^the envelope cannot be written$`, func() error {
				return os.MkdirAll(filepath.Join(os.Getenv(ReportDirEnv), "helper.json", "in-the-way"), 0o700)
			})
		}))
}

func TestAReportIsWrittenWholeOrNotAtAll(t *testing.T) {
	output, dir, failed := reportedRun(t, "TestHelperUnwritableEnvelopeSuite")
	if !failed || !strings.Contains(output, "could not write the conformance report") {
		t.Errorf("the run did not say its report could not be written:\n%s", output)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "helper.json" {
			t.Errorf("%s was left behind", entry.Name())
		}
	}
}
