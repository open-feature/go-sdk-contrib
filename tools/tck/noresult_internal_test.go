package tck

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/open-feature/go-sdk/openfeature"
)

func TestHelperNoBackendSuite(t *testing.T) {
	onlyAsHelper(t)
	// The file does not exist, so nothing is ever started.
	Run(t,
		WithName("helper"),
		WithComposeFile("testdata/no-such-compose.yaml"),
		WithBackendPorts(8013),
		WithProviderFromEndpoint(func(context.Context, BackendEndpoint) (openfeature.FeatureProvider, error) {
			return openfeature.NoopProvider{}, nil
		}),
	)
}

func TestABackendThatNeverStartsGivesNoResult(t *testing.T) {
	output, err := runHelper(t, "TestHelperNoBackendSuite")
	if err == nil {
		t.Fatalf("a suite without a backend passed:\n%s", output)
	}
	if !strings.Contains(output, "no result, the backend did not start") || tallyLine.MatchString(output) {
		t.Errorf("the output does not say there is no result:\n%s", output)
	}
}

func TestHelperFactorySkipsSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
		return nil, fmt.Errorf("not today: %w", godog.ErrSkip)
	}))
}

// skippingControl answers every reset with ErrSkip.
type skippingControl struct{ plainMemoryControl }

func (skippingControl) PrepareScenario(context.Context) error {
	return fmt.Errorf("not today: %w", godog.ErrSkip)
}

func TestHelperControlSkipsSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, WithControl(skippingControl{}))
}

// Only the capability gate may skip a canonical scenario, whatever else of the
// adoption answers with ErrSkip.
func TestASkipFromTheFactoryOrTheControlFailsConformance(t *testing.T) {
	for _, helper := range []string{"TestHelperFactorySkipsSuite", "TestHelperControlSkipsSuite"} {
		t.Run(helper, func(t *testing.T) {
			output, err := runHelper(t, helper)
			if err == nil || verdict(t, output, "conformance") != "failed" {
				t.Fatalf("conformance did not fail: %v\n%s", err, output)
			}
			want := "An integer flag resolves as an integer: 0 of 1 ran (1 skipped by something other than the capability gate)"
			if !strings.Contains(output, want) {
				t.Errorf("the failure does not name the scenario, want %q:\n%s", want, output)
			}
		})
	}
}

func TestHelperGateOnOwnTestsSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t,
		WithCapabilities(Variants),
		vendorFeature(`
  @variants
  Scenario: claimed
    Given a vendor step that passes

  @stale
  Scenario: unclaimed
    Given a vendor step that passes
`),
		passingStep())
}

func TestTheGateAppliesToOwnTests(t *testing.T) {
	output, err := runHelper(t, "TestHelperGateOnOwnTestsSuite")
	if err != nil || verdict(t, output, "own tests") != "passed" {
		t.Fatalf("own tests failed: %v\n%s", err, output)
	}
	_, passed, _, skipped := tally(t, output, "own tests")
	if passed != 1 || skipped != 1 || !strings.Contains(output, "skipped unclaimed: not claimed: @stale") {
		t.Errorf("want the claimed scenario run and the other skipped as not claimed:\n%s", output)
	}
}
