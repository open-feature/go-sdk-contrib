package tck

import (
	"slices"
	"strings"
	"testing"
)

// A run whose integrity check fails has no result: neither conformance nor own
// tests may read as passed.

func TestHelperReservedTagSuite(t *testing.T) {
	onlyAsHelper(t)
	inMemorySuite(t, vendorFeature("\n  @caching\n  Scenario: cached\n    Given a stable provider\n"))
}

func TestHelperUnknownTagSuite(t *testing.T) {
	onlyAsHelper(t)
	// The canonical scenarios tagged @targeting now carry a tag the vocabulary
	// does not know. This process runs nothing else.
	allCapabilities = slices.DeleteFunc(slices.Clone(allCapabilities), func(c Capability) bool { return c == Targeting })
	inMemorySuite(t, vendorFeature("\n  Scenario: fine\n    Given a stable provider\n"))
}

func TestHelperChangedAssetsSuite(t *testing.T) {
	onlyAsHelper(t)
	canonicalAssetsDigest = "not the digest of these assets"
	inMemorySuite(t)
}

func TestAFailedIntegrityCheckGivesNoResult(t *testing.T) {
	for _, tc := range []struct{ helper, want string }{
		{"TestHelperReservedTagSuite", "@caching"},
		{"TestHelperUnknownTagSuite", "@targeting"},
		{"TestHelperChangedAssetsSuite", "digest"},
		{"TestHelperDeadCapabilitySuite", "@ghost"},
	} {
		t.Run(tc.helper, func(t *testing.T) {
			output, err := runHelper(t, tc.helper)
			if err == nil {
				t.Fatalf("the run passed:\n%s", output)
			}
			if !strings.Contains(output, "no result") || !strings.Contains(output, tc.want) {
				t.Errorf("the output does not say there is no result because of %s:\n%s", tc.want, output)
			}
			if tallyLine.MatchString(output) || strings.Contains(output, "scenarios (") {
				t.Errorf("a result, or a scenario run, is shown although there is none:\n%s", output)
			}
		})
	}
}

func TestHelperRenamedGodogFieldSuite(t *testing.T) {
	onlyAsHelper(t)
	// What a newer godog that renamed or retyped the field would look like.
	godogFailedField = "renamed"
	inMemorySuite(t)
}

// A godog whose testing handle no longer holds the failure where it is read
// from would let a hook's failure pass, so there is no result.
func TestARenamedGodogFieldGivesNoResult(t *testing.T) {
	output, err := runHelper(t, "TestHelperRenamedGodogFieldSuite")
	if err == nil || !strings.Contains(output, "no result") || !strings.Contains(output, "godog") {
		t.Fatalf("a godog that cannot be read gave a result: %v\n%s", err, output)
	}
	if tallyLine.MatchString(output) {
		t.Errorf("a result is shown:\n%s", output)
	}
}
