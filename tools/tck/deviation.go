package tck

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// KnownDeviation says one thing: this provider fails to do something it is
// required to do.
//
// It explains a capability the provider does not claim, telling a defect from a
// design choice, or a basic scenario that fails. It is shown next to the result
// and never changes it: a run with a failing basic scenario still fails. One
// whose basic scenario passes is out of date: the output warns about it and
// leaves it out. A
// claimed capability cannot carry one, since its failure is the run's verdict.
//
// Check the requirement before writing one — a failed scenario is not yet a
// deviation, and a capability you cannot satisfy is not yet a defect.
// [Appendix F's rules] are normative and this type does not restate them.
//
// It lives on the base rather than with the reporting machinery because it is
// something an adopter writes, alongside tck.WithCapabilities. The JSON field
// names are here for the same reason, and match the other languages' reports so
// that a cross-language consumer need not know which language produced one.
//
// [Appendix F's rules]: https://github.com/open-feature/spec/blob/main/specification/appendix-f-provider-conformance.md#known-deviations
type KnownDeviation struct {
	// Capability is the capability the defect keeps unclaimed. Empty when the
	// defect makes a basic scenario fail, which Scenario then names. Never a
	// reserved or a claimed capability.
	Capability Capability `json:"capability,omitempty"`

	// Scenario is the name of the basic canonical scenario the defect makes
	// fail. Required when Capability is empty, and only then.
	Scenario string `json:"scenario,omitempty"`

	// Issue is where the gap is tracked, as an absolute URI such as the address
	// of an issue, and empty when it is not tracked anywhere yet. Optional.
	//
	// Use TrackedDeviation and UntrackedDeviation rather than setting this
	// directly, so that which of the two a deviation is stays a decision
	// someone made rather than a field someone forgot.
	Issue string `json:"issue,omitempty"`

	// Summary is what the gap is, in a form someone comparing providers can
	// use. Required.
	Summary string `json:"summary"`
}

// TrackedDeviation records a deviation that is tracked somewhere. For a basic
// scenario, pass an empty Capability and set Scenario on the result.
func TrackedDeviation(capability Capability, issue, summary string) KnownDeviation {
	return KnownDeviation{Capability: capability, Issue: issue, Summary: summary}
}

// UntrackedDeviation records a deviation that is not tracked anywhere yet.
//
// Worth declaring even so: naming the defect is what separates it from a
// capability the provider chose not to claim. Prefer TrackedDeviation as soon
// as there is an issue to point at. For a basic scenario, pass an empty
// Capability and set Scenario on the result.
func UntrackedDeviation(capability Capability, summary string) KnownDeviation {
	return KnownDeviation{Capability: capability, Summary: summary}
}

// IsTracked reports whether this deviation points at somewhere the gap is
// tracked.
func (d KnownDeviation) IsTracked() bool { return d.Issue != "" }

// validateDeviations reports whether the declared deviations say anything a
// consumer can use, naming what is wrong rather than emitting a report that
// records a defect without describing it.
//
// The rules are deliberately narrow: a deviation is prose written for a human
// comparing providers. The TCK checks that it says something, and that it is
// about an unclaimed capability or a named basic scenario.
//
// A capability the Go SDK cannot express is rejected, for a reason worth
// keeping separate from the reserved case: its scenarios do exist and are
// skipped, but they are skipped for every provider in this language regardless
// of what any of them does, so a deviation there would attribute a property of
// the SDK to the provider. See inexpressibleCapabilities.
func validateDeviations(deviations []KnownDeviation, claimed capabilitySet) error {
	var problems []error

	basics, err := basicScenarioNames()
	if err != nil {
		return fmt.Errorf("could not check the known deviations against the basic scenarios: %w", err)
	}

	for i, d := range deviations {
		if strings.TrimSpace(d.Summary) == "" {
			problems = append(problems, fmt.Errorf(
				"tck.WithKnownDeviations deviation %d has no Summary: a deviation exists to say what the gap is, and "+
					"one that does not say it leaves a consumer no better off than the bare skip it "+
					"accompanies", i))
		}

		if d.Issue != "" && !isAbsoluteURI(d.Issue) {
			problems = append(problems, fmt.Errorf(
				"tck.WithKnownDeviations deviation %d has the Issue %q, which is no absolute URI: give the "+
					"issue's whole address, or leave it empty", i, d.Issue))
		}

		if d.Capability != "" && d.Scenario != "" {
			problems = append(problems, fmt.Errorf(
				"tck.WithKnownDeviations deviation %d names both the capability %q and the scenario %q: "+
					"name the capability the defect keeps unclaimed, or the basic scenario it makes fail",
				i, d.Capability, d.Scenario))
			continue
		}

		if d.Capability == "" {
			switch {
			case d.Scenario == "":
				problems = append(problems, fmt.Errorf(
					"tck.WithKnownDeviations deviation %d has no Capability, so it has to name the basic "+
						"scenario the defect makes fail: set Scenario", i))
			case !basics[d.Scenario]:
				problems = append(problems, fmt.Errorf(
					"tck.WithKnownDeviations deviation %d names %q, which is no basic canonical scenario: "+
						"a deviation for a tagged scenario names the capability instead", i, d.Scenario))
			}
			continue
		}

		if claimed.has(d.Capability) {
			problems = append(problems, fmt.Errorf(
				"tck.WithKnownDeviations deviation %d names %q, which tck.WithCapabilities claims: a "+
					"deviation explains why a capability is not claimed and never excuses a failure. "+
					"Remove the claim or the deviation", i, d.Capability))
			continue
		}

		if _, known := CapabilityForTag(string(d.Capability)); !known {
			problems = append(problems, fmt.Errorf(
				"tck.WithKnownDeviations deviation %d names unknown capability %q: capabilities are the constants "+
					"declared in this package, one of %s",
				i, d.Capability, formatCapabilities(declarableCapabilities())))
			continue
		}

		if reason, inexpressible := d.Capability.IsInexpressible(); inexpressible {
			problems = append(problems, fmt.Errorf(
				"tck.WithKnownDeviations deviation %d names %q, which the Go SDK cannot express: %s. Its "+
					"scenarios are skipped for every provider written against this SDK whatever the "+
					"provider does, so a deviation here would record a property of the SDK as a defect "+
					"of your provider. Remove it",
				i, d.Capability, reason))
			continue
		}

		if d.Capability.IsReserved() {
			problems = append(problems, fmt.Errorf(
				"tck.WithKnownDeviations deviation %d names the reserved capability %q: no scenario carries that tag, "+
					"so there is nothing this deviation could explain and no result could show "+
					"the gap. Remove it, or name the capability whose scenarios the gap actually "+
					"affects",
				i, d.Capability))
		}
	}

	return errors.Join(problems...)
}

// isAbsoluteURI reports whether value can go into a report's issue field.
func isAbsoluteURI(value string) bool {
	parsed, err := url.Parse(value)
	// url.Parse lets a space through, which no URI holds.
	return err == nil && parsed.IsAbs() && !strings.ContainsFunc(value, func(r rune) bool { return r <= ' ' })
}
