package tck

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/open-feature/go-sdk/openfeature"
)

// claimsValidate reports what validation says about an adoption claiming the
// given capabilities.
func claimsValidate(claims ...Capability) error {
	return validConfig(WithCapabilities(claims...), WithUnavailableProvider(func(context.Context) (openfeature.FeatureProvider, error) {
		return openfeature.NoopProvider{}, nil
	})).validate()
}

// Claiming only @events runs nothing: both of its scenarios need a second
// capability.
func TestAClaimNothingCanTestIsRefused(t *testing.T) {
	err := claimsValidate(Events)
	if err == nil {
		t.Fatal("claiming @events alone was accepted, although no canonical scenario would test it")
	}
	for _, want := range []string{"@events", "@configuration-change", "@stale"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal does not mention %s: %v", want, err)
		}
	}
}

// Every capability claimed on its own is either testable or refused naming
// what to add, and adding it is enough. The cases come from the assets, so a
// new combination of tags is covered when it arrives.
func TestEveryCapabilityIsTestableOrSaysWhatToAdd(t *testing.T) {
	pickles, err := canonicalPickles()
	if err != nil {
		t.Fatal(err)
	}
	// needed is the capability tags of each canonical scenario.
	var needed [][]Capability
	for _, pickle := range pickles {
		var caps []Capability
		for _, tag := range pickle.Tags {
			if c, ok := CapabilityForTag(tag.Name); ok {
				caps = append(caps, c)
			}
		}
		needed = append(needed, caps)
	}
	testable := func(claim Capability, with []Capability) bool {
		return slices.ContainsFunc(needed, func(caps []Capability) bool {
			return slices.Contains(caps, claim) && !slices.ContainsFunc(caps, func(c Capability) bool {
				return !slices.Contains(with, c)
			})
		})
	}

	refused := 0
	for _, claim := range declarableCapabilities() {
		err := claimsValidate(claim)
		if testable(claim, []Capability{claim}) {
			if err != nil {
				t.Errorf("%s alone has a scenario to run and was refused: %v", claim, err)
			}
			continue
		}
		refused++
		if err == nil {
			t.Errorf("%s alone runs no scenario and was accepted", claim)
			continue
		}

		// Some capability the refusal names makes the claim testable.
		repaired := slices.ContainsFunc(declarableCapabilities(), func(add Capability) bool {
			return add != claim && strings.Contains(err.Error(), "add "+add.Tag()) &&
				testable(claim, []Capability{claim, add}) && claimsValidate(claim, add) == nil
		})
		if !repaired {
			t.Errorf("%s: the refusal names no capability whose addition is enough: %v", claim, err)
		}
	}
	if refused == 0 {
		t.Error("no capability is untestable alone, so this test no longer shows a refusal")
	}
}
