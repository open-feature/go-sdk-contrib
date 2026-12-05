// Package conformance runs the OpenFeature Provider Conformance Suite against
// the flagd provider, in each of its resolver modes, together with the
// flagd-testbed's flagd-specific tck-extensions scenarios.
//
// It is shared so that the provider's adoption in this repository and flagd's
// own integration tests run one suite with one set of declarations: flagd tests
// its server through this provider, so what the provider declares holds there
// too. flagd points the stack at a testbed image built from its sources with
// WithImage.
//
// The stack, the extension scenarios and the custom certificate come from the
// flagd-testbed Go module, so the testbed release is pinned in go.mod and needs
// no checkout.
//
//	func TestRPC(t *testing.T) {
//	    conformance.Run(t, conformance.RPC)
//	}
package conformance

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	testbed "github.com/open-feature/flagd-testbed/v4"
	flagd "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg"
	"github.com/open-feature/go-sdk-contrib/tools/tck"
	"github.com/open-feature/go-sdk/openfeature"
)

// Resolver is one of the provider's resolver modes, each a suite of its own:
// they are separately conformant, and any difference between their results is
// one an application would see when it switches resolver.
type Resolver int

const (
	// RPC evaluates remotely over gRPC.
	RPC Resolver = iota
	// InProcess syncs the ruleset over gRPC and evaluates locally.
	InProcess
	// File reads the ruleset off the disk.
	File
)

func (r Resolver) String() string {
	switch r {
	case RPC:
		return "rpc"
	case InProcess:
		return "in-process"
	case File:
		return "file"
	default:
		return "unknown"
	}
}

const (
	// The testbed's Compose service running flagd and its launchpad.
	backendService = "flagd"

	// The container-internal ports the two gRPC resolvers connect to. The file
	// suite waits on the sync port too: a flagd that listens has written its
	// flag file.
	rpcPort       = 8013
	inProcessPort = 8015

	envoyService       = "envoy"
	envoyRoutingPort   = 9211
	envoyForbiddenPort = 9212

	// A port on localhost that nothing listens on, for the
	// initialisation-failure scenarios. Deliberately not a port on the stack:
	// the stack must stay up for the whole suite, and simulated outages belong
	// to the control API.
	unavailablePort = 9999

	// The file the testbed's launchpad combines the ruleset into, in the
	// directory the Compose file mounts from FLAGS_DIR at /flags.
	flagFile = "allFlags.json"

	// Polling is the only way the file resolver learns of a change, so the
	// provider's default interval would have @configuration-change wait out
	// seconds per scenario.
	filePollMs = 100
)

// Option adjusts a suite for where it runs.
type Option func(*settings)

type settings struct {
	image       string
	version     string
	excludeTags []string
}

// WithImage replaces the flagd-testbed image the stack runs, for instance with
// one built from local flagd sources: image is the repository, version the
// tag. By default the stack runs the image of the testbed release in go.mod.
func WithImage(image, version string) Option {
	return func(s *settings) { s.image, s.version = image, version }
}

// WithExcludeTags deselects further extension scenarios, on top of the ones
// each suite already excludes. Calling it more than once accumulates.
func WithExcludeTags(tags ...string) Option {
	return func(s *settings) { s.excludeTags = append(s.excludeTags, tags...) }
}

// Shared by every suite: the resolvers coerce identically, so the defect is in
// the provider layer above any transport.
var numericCoercionDeviation = tck.TrackedDeviation(
	tck.NumericCoercion,
	"https://github.com/open-feature/go-sdk-contrib/issues/923",
	"The lossy half of the coercion rule is not enforced: evaluating float-flag (0.5) "+
		"through GetIntDetails returns 0 with no error code, rather than TYPE_MISMATCH with "+
		"the code default, so the fractional part is discarded silently. The lossless half "+
		"works and is not the defect: integer-flag (10) requested as a float is widened to 10 "+
		"with reason STATIC and no error code, which is why the capability is declared rather "+
		"than withheld. Every resolver behaves identically in both directions. One further "+
		"@numeric-coercion scenario fails here for a reason that is NOT the provider's: it asks "+
		"for integral-float-flag (10.0) as an integer, and that flag is absent from every "+
		"released flagd-testbed, so it fails with FLAG_NOT_FOUND "+
		"(open-feature/flagd-testbed#392).")

// suite is the per-resolver configuration: everything the suites differ in,
// and nothing else.
type suite struct {
	name        string
	backendPort int
	resolver    flagd.ProviderOption

	// source points a provider at the running stack, and missingSource at a
	// flag source nothing answers on.
	source        func(tck.BackendEndpoint) ([]flagd.ProviderOption, error)
	missingSource []flagd.ProviderOption

	excludeTags     []string
	capabilities    []tck.Capability
	knownDeviations []tck.KnownDeviation
	readyTimeout    time.Duration
	deadlineMs      int
	gracePeriod     int
}

// Run runs the suite for one resolver. It skips in -short mode.
func Run(t *testing.T, resolver Resolver, opts ...Option) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping the conformance suite in short mode")
	}

	var s settings
	for _, opt := range opts {
		opt(&s)
	}

	// Not t.TempDir: the launchpad writes into flags/ as the container's root
	// user, and a cleanup failure must not fail the suite.
	dir, err := os.MkdirTemp("", "flagd-conformance-*")
	if err != nil {
		t.Fatalf("creating the testbed directory: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	composeFile, err := testbed.Materialize(dir)
	if err != nil {
		t.Fatalf("writing the testbed assets: %v", err)
	}
	flagsDir := filepath.Join(dir, "flags-out")
	if err := os.Mkdir(flagsDir, 0o755); err != nil {
		t.Fatalf("creating the directory the testbed writes its flags to: %v", err)
	}

	var su suite
	switch resolver {
	case RPC:
		su = rpcSuite()
	case InProcess:
		su = inProcessSuite()
	case File:
		su = fileSuite(flagsDir)
	default:
		t.Fatalf("unknown resolver %d", resolver)
	}

	env := map[string]string{"FLAGS_DIR": flagsDir}
	if s.image != "" {
		env["IMAGE"] = s.image
		env["VERSION"] = s.version
	}

	steps := &extensionSteps{testbedDir: dir}

	tck.Run(t,
		tck.WithName(su.name),

		tck.WithComposeFile(composeFile),
		tck.WithComposeEnv(env),
		tck.WithBackendService(backendService),
		tck.WithBackendPorts(su.backendPort),
		tck.WithAdditionalPorts(envoyService, envoyRoutingPort, envoyForbiddenPort),

		// flagd-testbed's scenarios beyond the canonical set, each tagged with
		// the resolvers it applies to. Every resolver buckets with fractional v3;
		// @ext-config builds options with no provider at all; @resolve needs the
		// resolve operator, which this provider's evaluator does not implement
		// yet.
		tck.WithFeatures(testbed.TCKExtensions()),
		tck.WithSteps(steps.register),
		tck.WithIncludeTags("@"+resolver.String()),
		tck.WithExcludeTags(append(append([]string{"@fractional-v2", "@ext-config", "@resolve"}, su.excludeTags...), s.excludeTags...)...),

		tck.WithProviderFromEndpoint(func(ctx context.Context, endpoint tck.BackendEndpoint) (openfeature.FeatureProvider, error) {
			steps.recordEndpoint(endpoint)
			flags, err := su.source(endpoint)
			if err != nil {
				return nil, err
			}
			scenario, err := scenarioProviderOptions(optionsFrom(ctx), endpoint)
			if err != nil {
				return nil, err
			}
			options := append([]flagd.ProviderOption{su.resolver}, flags...)
			return flagd.NewProvider(append(append(options,
				flagd.WithDeadline(su.deadlineMs),
				flagd.WithRetryGracePeriod(su.gracePeriod),
				flagd.WithRetryBackoffMs(500),
			), scenario...)...)
		}),

		// Pointed at a flag source nothing answers on, never at the backend
		// under test — that has to stay up, and simulated outages belong to the
		// control API. The deadlines are deliberately short: the scenario
		// asserts that failure is reported promptly, so a provider that took
		// 30 seconds to give up would pass a test about eventual failure and
		// fail the one that matters.
		tck.WithUnavailableProvider(func(ctx context.Context) (openfeature.FeatureProvider, error) {
			options := append([]flagd.ProviderOption{su.resolver}, su.missingSource...)
			options = append(options,
				flagd.WithDeadline(500),
				flagd.WithRetryGracePeriod(1),
				flagd.WithRetryBackoffMs(100),
			)
			if o := optionsFrom(ctx); o.forbidden || o.targetURI != "" || len(o.options) > 0 {
				endpoint, err := steps.recordedEndpoint()
				if err != nil {
					return nil, err
				}
				scenario, err := scenarioProviderOptions(o, endpoint)
				if err != nil {
					return nil, err
				}
				options = append(options, scenario...)
			}
			return flagd.NewProvider(options...)
		}),

		tck.WithCapabilities(su.capabilities...),
		tck.WithKnownDeviations(su.knownDeviations...),

		tck.WithReadyTimeout(su.readyTimeout),
		tck.WithEventTimeout(15*time.Second),
	)
}

func rpcSuite() suite {
	return suite{
		name:          "flagd-rpc",
		backendPort:   rpcPort,
		resolver:      flagd.WithRPCResolver(),
		source:        hostAndPort(rpcPort),
		missingSource: closedPort(),

		// Withheld here, each measured rather than inferred:
		//
		//   tck.Stale -- this resolver sends PROVIDER_ERROR on connection loss
		//     and never emits PROVIDER_STALE, so the @stale scenario times out
		//     waiting for one. The in-process resolver does emit it, which is
		//     the one behavioural difference between the two gRPC resolvers.
		//   tck.Reinitialization -- Shutdown clears the provider's initialised
		//     flag so a second Init proceeds, but the event stream never
		//     signals ready again and Init returns "provider initialization
		//     deadline exceeded".
		//   tck.LargeIntegers -- large-integer-flag and huge-integer-flag are
		//     absent from the pinned testbed image, so the capability cannot be
		//     verified against this backend at all (flagd-testbed#392). Nothing
		//     here is the provider's: Go's ResolveIntValue is int64 and has
		//     room for both values.
		//
		// tck.NumericCoercion is declared with a known deviation.
		capabilities: []tck.Capability{
			tck.Events,
			tck.Lifecycle,
			tck.ConfigurationChange,
			tck.Object,
			tck.NumericCoercion,
			tck.Variants,
			tck.DisabledFlags,
			tck.Targeting,
			tck.StandardReasons,
			tck.UnavailableInit,
			tck.StringTyping,
			tck.FullyTypedValues,
		},
		knownDeviations: []tck.KnownDeviation{numericCoercionDeviation},

		// The RPC resolver asks flagd to resolve each flag, so it is ready as
		// soon as the stream is up.
		readyTimeout: 30 * time.Second,
		deadlineMs:   1000,
		gracePeriod:  10,
	}
}

func inProcessSuite() suite {
	return suite{
		name:          "flagd-in-process",
		backendPort:   inProcessPort,
		resolver:      flagd.WithInProcessResolver(),
		source:        hostAndPort(inProcessPort),
		missingSource: closedPort(),

		// As RPC, except that tck.Stale IS declared: this resolver emits
		// PROVIDER_STALE on connection loss and only escalates to
		// PROVIDER_ERROR once the retry grace period expires.
		capabilities: []tck.Capability{
			tck.Events,
			tck.Lifecycle,
			tck.Stale,
			tck.ConfigurationChange,
			tck.Object,
			tck.NumericCoercion,
			tck.Variants,
			tck.DisabledFlags,
			tck.Targeting,
			tck.StandardReasons,
			tck.UnavailableInit,
			tck.StringTyping,
			tck.FullyTypedValues,
		},
		knownDeviations: []tck.KnownDeviation{numericCoercionDeviation},

		// In-process syncs the whole ruleset before reporting ready, so it
		// needs longer than RPC to initialise.
		readyTimeout: 60 * time.Second,
		deadlineMs:   15000,

		// The grace period has to outlast the outage in the @stale scenario.
		// The resolver goes STALE immediately on connection loss and escalates
		// to ERROR when this expires, so too short a value would turn a
		// scenario about staleness into one about failure.
		gracePeriod: 30,
	}
}

func fileSuite(flagsDir string) suite {
	return suite{
		name:        "flagd-file",
		backendPort: inProcessPort,
		resolver:    flagd.WithFileResolver(),

		source: func(tck.BackendEndpoint) ([]flagd.ProviderOption, error) {
			return []flagd.ProviderOption{
				flagd.WithOfflineFilePath(filepath.Join(flagsDir, flagFile)),
				flagd.WithOfflinePollMs(filePollMs),
			}, nil
		},
		missingSource: []flagd.ProviderOption{
			flagd.WithOfflineFilePath(filepath.Join(flagsDir, "not-existing")),
			flagd.WithOfflinePollMs(filePollMs),
		},

		// Every @ext-connection scenario is about a gRPC connection this
		// resolver does not have, and @metadata-provider reads a selector
		// flag file the launchpad leaves out of allFlags.json.
		excludeTags: []string{"@ext-connection", "@metadata-provider"},

		// As in-process, minus tck.Stale: the only outage the control API can
		// stage stops flagd's listeners, and a file already on disk survives
		// that, so nothing causes the stale event the scenario waits for.
		capabilities: []tck.Capability{
			tck.Events,
			tck.Lifecycle,
			tck.ConfigurationChange,
			tck.Object,
			tck.NumericCoercion,
			tck.Variants,
			tck.DisabledFlags,
			tck.Targeting,
			tck.StandardReasons,
			tck.UnavailableInit,
			tck.StringTyping,
			tck.FullyTypedValues,
		},
		knownDeviations: []tck.KnownDeviation{numericCoercionDeviation},

		readyTimeout: 30 * time.Second,
		deadlineMs:   1000,
		gracePeriod:  10,
	}
}

// hostAndPort is the flag source of the two gRPC resolvers.
func hostAndPort(port int) func(tck.BackendEndpoint) ([]flagd.ProviderOption, error) {
	return func(endpoint tck.BackendEndpoint) ([]flagd.ProviderOption, error) {
		mapped, err := endpoint.Port(port)
		if err != nil {
			return nil, err
		}
		return []flagd.ProviderOption{flagd.WithHost(endpoint.Host()), flagd.WithPort(uint16(mapped))}, nil
	}
}

func closedPort() []flagd.ProviderOption {
	return []flagd.ProviderOption{flagd.WithHost("localhost"), flagd.WithPort(unavailablePort)}
}
