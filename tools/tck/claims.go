package tck

import (
	"fmt"
	"io"
	"strings"
)

// mustBehind names the requirement the specification makes a MUST that only
// scenarios behind a capability test, so that leaving it unclaimed leaves the
// MUST unchecked. Appendix F marks these; the run does not fail for them.
var mustBehind = map[Capability]string{
	Lifecycle:       "requirements 2.8.2 and 2.8.3",
	UnavailableInit: "requirement 2.8.3",
	Object:          "requirement 2.2.2.1",
}

// writeClaims lists the capabilities in the three groups Appendix F asks for:
// claimed, not claimed, and not expressible in Go. Reserved capabilities are in
// none, since no provider can claim them.
func writeClaims(out io.Writer, name string, claimed capabilitySet) {
	var has, lacks, cannot []string
	for _, capability := range allCapabilities {
		if capability.IsReserved() {
			continue
		}
		if _, inexpressible := capability.IsInexpressible(); inexpressible {
			cannot = append(cannot, capability.Tag())
			continue
		}
		if claimed.has(capability) {
			has = append(has, capability.Tag())
			continue
		}
		entry := capability.Tag()
		if requirement, ok := mustBehind[capability]; ok {
			entry = fmt.Sprintf("%s (a MUST behind it: %s)", entry, requirement)
		}
		lacks = append(lacks, entry)
	}

	list := func(entries []string, separator string) string {
		if len(entries) == 0 {
			return "none"
		}
		return strings.Join(entries, separator)
	}
	_, _ = fmt.Fprintf(out, "tck [%s]: claimed: %s\n", name, list(has, " "))
	_, _ = fmt.Fprintf(out, "tck [%s]: not claimed: %s\n", name, list(lacks, ", "))
	_, _ = fmt.Fprintf(out, "tck [%s]: not expressible in Go: %s\n", name, list(cannot, " "))
}

// splitDeviations separates the known deviations that still hold from those
// that are out of date: ones naming a basic scenario that passed, every row of
// it. Only the first are shown and, once there is a report, reported. Neither
// kind changes the outcome.
func (r *runner) splitDeviations(conformance []scenarioResult) (current, outOfDate []KnownDeviation) {
	// Without the expectation no entry can be shown to be out of date.
	expected, err := canonicalExpectation()
	if err != nil {
		return r.cfg.KnownDeviations, nil
	}

	for _, deviation := range r.cfg.KnownDeviations {
		if deviation.Capability == "" && scenarioPassed(deviation.Scenario, expected, conformance) {
			outOfDate = append(outOfDate, deviation)
			continue
		}
		current = append(current, deviation)
	}
	return current, outOfDate
}

// scenarioPassed reports whether every canonical scenario of that name ran and
// passed.
func scenarioPassed(name string, expected map[canonicalScenario]int, results []scenarioResult) bool {
	want, passed := 0, 0
	for scenario, count := range expected {
		if scenario.name == name {
			want += count
		}
	}
	for _, result := range results {
		if result.name != name || !isCanonicalFeature(result.uri) {
			continue
		}
		if result.outcome != outcomePassed {
			return false
		}
		passed++
	}
	return want > 0 && passed >= want
}

// writeContext lists what every result is shown with: the claims, the type of
// backend control, and the known deviations, with a warning for each entry that
// is out of date.
func (r *runner) writeContext(out io.Writer, conformance []scenarioResult) {
	writeClaims(out, r.cfg.Name, r.caps)
	_, _ = fmt.Fprintf(out, "tck [%s]: backend control: %s, %s\n",
		r.cfg.Name, backendTypeOf(r.cfg.Control), r.cfg.Control.Description())

	current, outOfDate := r.splitDeviations(conformance)
	for _, deviation := range current {
		subject := string(deviation.Capability)
		if subject == "" {
			subject = fmt.Sprintf("%q", deviation.Scenario)
		}
		issue := deviation.Issue
		if issue == "" {
			issue = "not tracked"
		}
		_, _ = fmt.Fprintf(out, "tck [%s]: known deviation: %s: %s (%s)\n",
			r.cfg.Name, subject, deviation.Summary, issue)
	}
	for _, deviation := range outOfDate {
		_, _ = fmt.Fprintf(out, "tck [%s]: WARNING: the basic scenario %q passed, so remove the known "+
			"deviation that names it (%s)\n", r.cfg.Name, deviation.Scenario, deviation.Summary)
	}
}
