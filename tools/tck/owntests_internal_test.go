package tck

import (
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

// passingStep is the one step the helpers' extension scenarios use.
func passingStep() Option {
	return WithSteps(func(ctx *godog.ScenarioContext) {
		ctx.Step(`^a vendor step that passes$`, func() error { return nil })
	})
}

func TestHelperIncludeMatchesNothingSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, vendorFeature("\n  Scenario: untagged\n    Given a vendor step that passes\n"),
		passingStep(), WithIncludeTags("@nobody"))
}

func TestHelperNoScenarioSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, vendorFeature(""), passingStep())
}

func TestHelperEmptyExamplesSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, vendorFeature(`
  Scenario Outline: rows
    Given a vendor step that <does>

    Examples:
      | does |
`), passingStep())
}

func TestHelperOnlyGatedOwnScenariosSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, vendorFeature("\n  @stale\n  Scenario: needs stale\n    Given a vendor step that passes\n"),
		passingStep())
}

// Own tests of which nothing ran are not passed, unless the capability gate
// alone skipped them.
func TestOwnTestsThatRanNothingFail(t *testing.T) {
	for _, helper := range []string{
		"TestHelperIncludeMatchesNothingSuite",
		"TestHelperNoScenarioSuite",
		"TestHelperEmptyExamplesSuite",
	} {
		t.Run(helper, func(t *testing.T) {
			output, err := runHelper(t, helper)
			if err == nil || verdict(t, output, "own tests") != "failed" {
				t.Errorf("own tests that ran nothing did not fail: %v\n%s", err, output)
			}
		})
	}
}

func TestOwnTestsSkippedByTheGateAlonePass(t *testing.T) {
	output, err := runHelper(t, "TestHelperOnlyGatedOwnScenariosSuite")
	if err != nil || verdict(t, output, "own tests") != "passed" {
		t.Errorf("own tests skipped as not claimed failed: %v\n%s", err, output)
	}
}

func TestHelperSelectionGatedSuite(t *testing.T) {
	onlyAsHelper(t)
	// The include tag matches one scenario, which the gate then skips.
	inMemorySuite(t, vendorFeature(`
  @mine @stale
  Scenario: selected
    Given a vendor step that passes

  Scenario: left out
    Given a vendor step that passes
`), passingStep(), WithIncludeTags("@mine"))
}

// A gate skip shows that the selection matched something.
func TestASelectionTheGateSkipsAllOfPasses(t *testing.T) {
	output, err := runHelper(t, "TestHelperSelectionGatedSuite")
	if err != nil || verdict(t, output, "own tests") != "passed" {
		t.Errorf("own tests whose selection the gate skipped failed: %v\n%s", err, output)
	}
}

func TestHelperExcludedUndefinedSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, vendorFeature(`
  Scenario: kept
    Given a vendor step that passes

  @parked
  Scenario: parked
    Given a step nobody defined
`), passingStep(), WithExcludeTags("@parked"))
}

// An excluded scenario is listed with its tag, and its undefined steps fail
// nothing: it is not handed to godog at all.
func TestAnExcludedScenarioIsListedAndNotRun(t *testing.T) {
	output, err := runHelper(t, "TestHelperExcludedUndefinedSuite")
	if err != nil || verdict(t, output, "own tests") != "passed" {
		t.Fatalf("own tests failed: %v\n%s", err, output)
	}
	want := "skipped parked: extension scenario carries @parked, which tck.WithExcludeTags names"
	if !strings.Contains(output, want) {
		t.Errorf("want %q in:\n%s", want, output)
	}
}
