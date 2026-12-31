package process

import (
	"math"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	v1 "buf.build/gen/go/open-feature/flagd/protocolbuffers/go/flagd/sync/v1"
	"github.com/google/go-cmp/cmp"
	"github.com/open-feature/go-sdk/openfeature"
	"google.golang.org/grpc"

	syncv1grpc "buf.build/gen/go/open-feature/flagd/grpc/go/flagd/sync/v1/syncv1grpc"
)

// Metadata of the flag set and of each flag, with every kind of number.
const metadataFlags = `{
	"metadata": {"set-integer": 3, "set-fraction": 3.5, "set-negative": -4},
	"flags": {
		"bool":   {"state": "ENABLED", "variants": {"a": true},  "defaultVariant": "a", "metadata": ` + flagMetadata + `},
		"string": {"state": "ENABLED", "variants": {"a": "x"},   "defaultVariant": "a", "metadata": ` + flagMetadata + `},
		"float":  {"state": "ENABLED", "variants": {"a": 2.0},   "defaultVariant": "a", "metadata": ` + flagMetadata + `},
		"int":    {"state": "ENABLED", "variants": {"a": 2},     "defaultVariant": "a", "metadata": ` + flagMetadata + `},
		"object": {"state": "ENABLED", "variants": {"a": {"n": 1}}, "defaultVariant": "a", "metadata": ` + flagMetadata + `}
	}
}`

const flagMetadata = `{
	"integer": 1, "whole-float": 10.0, "fraction": 1.5, "negative": -7, "negative-fraction": -0.5,
	"large": 1152921504606846976, "lowest": -9223372036854775808, "too-large": 9223372036854775808,
	"huge": 1e300, "string": "1", "boolean": true
}`

var wantMetadata = map[string]any{
	"set-integer": int64(3), "set-fraction": 3.5, "set-negative": int64(-4),
	"integer": int64(1), "whole-float": int64(10), "fraction": 1.5, "negative": int64(-7), "negative-fraction": -0.5,
	"large": int64(1) << 60, "lowest": int64(math.MinInt64), "too-large": float64(math.MaxInt64), "huge": 1e300,
	"string": "1", "boolean": true,
}

// assertMetadata evaluates one flag of each type. Whole numbers in flag and flag
// set metadata are int64, and flag values are left as they are.
func assertMetadata(t *testing.T, service *InProcess) {
	t.Helper()
	ctx := t.Context()
	object := service.ResolveObject(ctx, "object", nil, map[string]any{})
	for name, detail := range map[string]openfeature.ProviderResolutionDetail{
		"bool":   service.ResolveBoolean(ctx, "bool", false, map[string]any{}).ProviderResolutionDetail,
		"string": service.ResolveString(ctx, "string", "", map[string]any{}).ProviderResolutionDetail,
		"float":  service.ResolveFloat(ctx, "float", 0, map[string]any{}).ProviderResolutionDetail,
		"int":    service.ResolveInt(ctx, "int", 0, map[string]any{}).ProviderResolutionDetail,
		"object": object.ProviderResolutionDetail,
	} {
		t.Run(name, func(t *testing.T) {
			if err := detail.Error(); err != nil {
				t.Fatal(err)
			}
			for key, want := range wantMetadata {
				if diff := cmp.Diff(want, detail.FlagMetadata[key]); diff != "" {
					t.Errorf("%s (-want +got):\n%s", key, diff)
				}
			}
		})
	}
	// A flag value is not metadata: its whole number stays a float64.
	if diff := cmp.Diff(map[string]any{"n": float64(1)}, object.Value); diff != "" {
		t.Errorf("object flag value (-want +got):\n%s", diff)
	}
}

func awaitReady(t *testing.T, service *InProcess) {
	t.Helper()
	if err := service.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(service.Shutdown)
	select {
	case event := <-service.EventChannel():
		if event.EventType != openfeature.ProviderReady {
			t.Fatalf("got the event %s: %s", event.EventType, event.Message)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the provider did not become ready")
	}
}

func TestFileResolverMetadataNumbers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "flags.json")
	if err := os.WriteFile(path, []byte(metadataFlags), 0o600); err != nil {
		t.Fatal(err)
	}
	service := NewInProcessService(Configuration{OfflineFlagSource: path})
	awaitReady(t, service)

	assertMetadata(t, service)
}

func TestInProcessResolverMetadataNumbers(t *testing.T) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	syncv1grpc.RegisterFlagSyncServiceServer(server, &bufferedServer{
		listener:      listener,
		mockResponses: []*v1.SyncFlagsResponse{{FlagConfiguration: metadataFlags}},
	})
	go func() { _ = server.Serve(listener) }()
	// Registered first, so it runs after the service has shut down.
	t.Cleanup(server.Stop)

	service := NewInProcessService(Configuration{Host: "localhost", Port: listener.Addr().(*net.TCPAddr).Port})
	awaitReady(t, service)

	assertMetadata(t, service)
}

// The conversion is done in place on the map the evaluator returns, so that map
// has to be the evaluation's own: not shared with another one, nor with the
// flag store. Run with -race.
func TestMetadataIsNotSharedBetweenEvaluations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "flags.json")
	if err := os.WriteFile(path, []byte(metadataFlags), 0o600); err != nil {
		t.Fatal(err)
	}
	service := NewInProcessService(Configuration{OfflineFlagSource: path, Selector: "flagSetId="})
	awaitReady(t, service)
	plain := NewInProcessService(Configuration{OfflineFlagSource: path})
	awaitReady(t, plain)

	for name, service := range map[string]*InProcess{"with a selector": service, "without": plain} {
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				for range 50 {
					for _, key := range []string{"bool", "no such flag"} {
						metadata := service.ResolveBoolean(t.Context(), key, false, map[string]any{}).FlagMetadata
						if _, written := metadata["written by a caller"]; written {
							t.Errorf("%s: %s: an earlier caller's map was handed out again", name, key)
						}
						metadata["written by a caller"] = true
						metadata["integer"] = "overwritten"
					}
				}
			})
		}
		wg.Wait()
		got := service.ResolveBoolean(t.Context(), "bool", false, map[string]any{}).FlagMetadata
		if diff := cmp.Diff(int64(1), got["integer"]); diff != "" {
			t.Errorf("%s: the stored flag was changed (-want +got):\n%s", name, diff)
		}
	}
}
