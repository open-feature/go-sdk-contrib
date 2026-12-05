//go:build tck

package tck

import (
	"testing"

	"github.com/open-feature/go-sdk-contrib/tests/flagd/v2/conformance"
)

// The OpenFeature Provider Conformance Suite, run against the flagd provider in
// each of its resolver modes, with flagd-testbed's extension scenarios. The
// suites, their declarations and the extension steps live in
// tests/flagd/conformance, which flagd's own integration tests share; README.md
// has what each resolver declares and the tally to read a red run against.

func TestFlagdRPCConformance(t *testing.T) {
	conformance.Run(t, conformance.RPC)
}

func TestFlagdInProcessConformance(t *testing.T) {
	conformance.Run(t, conformance.InProcess)
}

func TestFlagdFileConformance(t *testing.T) {
	conformance.Run(t, conformance.File)
}
