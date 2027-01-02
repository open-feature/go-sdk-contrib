package tck

import (
	"context"
	"strings"
	"testing"

	"github.com/open-feature/go-sdk/openfeature"
)

// A KnownDeviation is the only thing that distinguishes a capability withheld
// because the provider does not have it from one withheld because it is
// broken. The results cannot: both are a skip carrying the same reason. So
// what these tests pin is that a deviation says something — an entry that
// records a defect without describing it is worth less than the skip it
// accompanies — and that it cannot be about a tag no scenario carries.

// deviationConfig is a configuration that validates, so that a test naming one bad
// deviation sees that deviation's error and not a pile of unrelated ones.
func deviationConfig(deviations ...KnownDeviation) *config {
	return newConfig([]Option{
		WithName("deviation"),
		WithControl(stubControl{}),
		WithProvider(func(context.Context) (openfeature.FeatureProvider, error) {
			return openfeature.NoopProvider{}, nil
		}),
		WithCapabilities(Object),
		WithKnownDeviations(deviations...),
	})
}

func TestTheDeviationConstructorsDifferOnlyInWhetherTheGapIsTracked(t *testing.T) {
	const issue = "https://github.com/open-feature/flagd/issues/1996"

	tracked := TrackedDeviation(NumericCoercion, issue, "narrows 0.5 to 0 with no error code")
	if tracked.Capability != NumericCoercion {
		t.Errorf("TrackedDeviation kept capability %q, want %q", tracked.Capability, NumericCoercion)
	}
	if tracked.Issue != issue {
		t.Errorf("TrackedDeviation kept issue %q, want %q", tracked.Issue, issue)
	}
	if tracked.Summary != "narrows 0.5 to 0 with no error code" {
		t.Errorf("TrackedDeviation kept summary %q", tracked.Summary)
	}
	if !tracked.IsTracked() {
		t.Error("a deviation carrying an issue reports IsTracked false")
	}

	untracked := UntrackedDeviation(Lifecycle, "cannot be initialised again after shutdown")
	if untracked.Capability != Lifecycle {
		t.Errorf("UntrackedDeviation kept capability %q, want %q", untracked.Capability, Lifecycle)
	}
	if untracked.Issue != "" {
		t.Errorf("UntrackedDeviation invented the issue %q", untracked.Issue)
	}
	if untracked.IsTracked() {
		t.Error("a deviation carrying no issue reports IsTracked true")
	}
}

func TestValidateRejectsADeviationThatDoesNotSayWhatTheGapIs(t *testing.T) {
	cfg := deviationConfig(UntrackedDeviation(NumericCoercion, ""))

	err := cfg.validate()
	if err == nil {
		t.Fatal("validate accepted a deviation with no summary; the entry would record that " +
			"something is broken without saying what")
	}
	if !strings.Contains(err.Error(), "Summary") {
		t.Errorf("the error does not mention Summary: %v", err)
	}
}

// A reserved capability is carried by no scenario, so nothing was skipped for a
// deviation about it to explain. Declaring one is already rejected; a deviation
// naming one is the same mistake arriving through the other half of the
// declaration vocabulary, and it has to be caught in both.
func TestValidateRejectsADeviationNamingAReservedCapability(t *testing.T) {
	for _, reserved := range reservedCapabilities {
		cfg := deviationConfig(UntrackedDeviation(reserved, "something is wrong here"))

		err := cfg.validate()
		if err == nil {
			t.Errorf("validate accepted a deviation naming the reserved capability %s", reserved)
			continue
		}
		if !strings.Contains(err.Error(), string(reserved)) {
			t.Errorf("the error for %s does not name it: %v", reserved, err)
		}
	}
}

func TestValidateRejectsADeviationNamingAnUnknownCapability(t *testing.T) {
	cfg := deviationConfig(UntrackedDeviation("@invented", "something is wrong here"))

	err := cfg.validate()
	if err == nil {
		t.Fatal("validate accepted a deviation naming a capability the vocabulary does not have")
	}
	if !strings.Contains(err.Error(), "@invented") {
		t.Errorf("the error does not name the unknown capability: %v", err)
	}
}

// Silence is not a claim, and must not be an error either: a provider with no
// known gaps declares nothing.
func TestValidateAcceptsNoDeviationsAtAll(t *testing.T) {
	if err := deviationConfig().validate(); err != nil {
		t.Errorf("validate rejected a config declaring no deviations: %v", err)
	}
}

// A summary of white space says as little as an empty one.
func TestABlankDeviationSummaryIsRefused(t *testing.T) {
	for _, summary := range []string{"", " ", "\t\n"} {
		if err := validateDeviations([]KnownDeviation{{Capability: Lifecycle, Summary: summary}}, capabilitySet{}); err == nil {
			t.Errorf("a deviation with summary %q was accepted", summary)
		}
	}
}

// A deviation explains a capability the provider does not claim, or a basic
// scenario that fails. It never goes with a claim: a claimed capability's
// failure is the run's verdict.
func TestADeviationGoesWithNoClaimAndNamesItsBasicScenario(t *testing.T) {
	const basic = "An integer flag resolves as an integer"

	for _, tc := range []struct {
		name      string
		deviation KnownDeviation
		refused   string
	}{
		{"a claimed capability", UntrackedDeviation(Object, "drops nested members"), "claims"},
		{"a basic scenario unnamed", UntrackedDeviation("", "rounds integers"), "name the basic scenario"},
		{"a scenario that does not exist", KnownDeviation{Scenario: "no such", Summary: "x"}, "no basic canonical scenario"},
		{"a gated scenario", KnownDeviation{
			Scenario: "A float flag is not silently narrowed to an integer", Summary: "x",
		}, "no basic canonical scenario"},
		{"a capability and a scenario", KnownDeviation{Capability: Lifecycle, Scenario: basic, Summary: "x"}, "both"},
		{"an unclaimed capability", UntrackedDeviation(Lifecycle, "init never reports an error"), ""},
		{"a basic scenario", KnownDeviation{Scenario: basic, Summary: "rounds integers"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := deviationConfig(tc.deviation).validate()
			switch {
			case tc.refused == "" && err != nil:
				t.Errorf("refused: %v", err)
			case tc.refused != "" && err == nil:
				t.Error("accepted")
			case tc.refused != "" && !strings.Contains(err.Error(), tc.refused):
				t.Errorf("the refusal does not say %q: %v", tc.refused, err)
			}
		})
	}
}
