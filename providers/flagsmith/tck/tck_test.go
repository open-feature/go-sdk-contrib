//go:build tck

package tck_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	flagsmithClient "github.com/Flagsmith/flagsmith-go-client/v5"
	flagsmith "github.com/open-feature/go-sdk-contrib/providers/flagsmith/pkg"
	"github.com/open-feature/go-sdk-contrib/tools/tck"
	"github.com/open-feature/go-sdk/openfeature"
)

// The backend is https://github.com/Flagsmith/flagsmith-tck-testbed: Flagsmith's
// Edge Proxy, and a launchpad that serves it the canonical flags and implements
// the control API. Nothing here talks to Flagsmith's own servers: every client
// is given the testbed's address.
const (
	// Fixed by the testbed; the control API cannot hand connection parameters to a provider.
	serverSideKey = "ser.provider-tck-server-key"

	composeFile = "testdata/docker-compose.yaml"
	proxyPort   = 8000
)

// TestFlagsmithRemoteConformance runs the suite against remote evaluation: the
// provider asks the Edge Proxy, whose Python engine evaluates.
//
// Claimed is what passes completely. README.md says why the rest is not.
func TestFlagsmithRemoteConformance(t *testing.T) {
	runConformance(t, "flagsmith-remote", false,
		tck.WithCapabilities(
			tck.Object,
			tck.DisabledFlags,
			tck.LargeIntegers,
			tck.StringTyping,
			tck.Targeting,
		),
	)
}

// TestFlagsmithLocalConformance runs the suite against local evaluation: the
// client fetches the environment document and evaluates with its Go engine.
//
// Nothing is claimed, and every basic scenario that evaluates a flag fails: the
// provider reports READY before the client has fetched any flags.
func TestFlagsmithLocalConformance(t *testing.T) {
	runConformance(t, "flagsmith-local", true, tck.WithKnownDeviations(readyBeforeFlags()...))
}

// readyBeforeFlags names each basic scenario that fails because the flags are
// not there yet.
func readyBeforeFlags() []tck.KnownDeviation {
	const issue = "https://github.com/Flagsmith/flagsmith-tck-testbed/issues/19"
	const summary = "With local evaluation the provider has no initialisation, so it is READY before " +
		"the client has fetched the environment, and returns the code default with GENERAL until it has."

	var deviations []tck.KnownDeviation
	for _, scenario := range []string{
		"Requesting the wrong type returns the code default",
		"An unknown flag key returns the code default",
		"Resolve values",
		"A falsy value is a value, not an absence",
		"A large integer resolves without loss of precision",
		"An integer flag resolves as an integer",
		"A float flag resolves as a float",
		"Supplying an evaluation context does not disturb an untargeted resolution",
	} {
		deviations = append(deviations, tck.KnownDeviation{Scenario: scenario, Issue: issue, Summary: summary})
	}
	return deviations
}

func runConformance(t *testing.T, name string, local bool, options ...tck.Option) {
	tck.Run(t, append(options,
		tck.WithName(name),

		tck.WithComposeFile(composeFile),
		tck.WithBackendPorts(proxyPort),
		tck.WithStartupTimeout(90*time.Second),

		tck.WithProviderFromEndpoint(func(ctx context.Context, endpoint tck.BackendEndpoint) (openfeature.FeatureProvider, error) {
			port, err := endpoint.Port(proxyPort)
			if err != nil {
				return nil, err
			}
			// The client appends "flags/" and "environment-document/" itself, so
			// this is the API root, with its trailing slash.
			options := []flagsmithClient.Option{
				flagsmithClient.WithBaseURL(fmt.Sprintf("http://%s:%d/api/v1/", endpoint.Host(), port)),
			}
			if local {
				// The scenario's context: the client polls until it ends.
				options = append(options, flagsmithClient.WithLocalEvaluation(ctx))
			}
			// The provider is handed over as an application gets it. It has no
			// initialisation, so the SDK reports it READY before a local client
			// has fetched any flags, and this adoption does not wait for them.
			return flagsmith.NewProvider(flagsmithClient.NewClient(serverSideKey, options...)), nil
		}),
	)...)
}
