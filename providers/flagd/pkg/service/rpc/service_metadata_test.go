package rpc

import (
	"math"
	"strconv"
	"sync"
	"testing"

	schemaV2 "buf.build/gen/go/open-feature/flagd/protocolbuffers/go/flagd/evaluation/v2"
	"github.com/go-logr/logr"
	"github.com/google/go-cmp/cmp"
	of "github.com/open-feature/go-sdk/openfeature"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/open-feature/go-sdk-contrib/providers/flagd/internal/cache"
)

// flagd sends metadata as a protobuf Struct, where every number is a double and
// the flag set's entries are already merged with the flag's.
func TestRPCResolverMetadataNumbers(t *testing.T) {
	metadata, err := structpb.NewStruct(map[string]any{
		"set-integer": 3, "set-fraction": 3.5, "set-negative": -4,
		"integer": 1, "whole-float": 10.0, "fraction": 1.5, "negative": -7, "negative-fraction": -0.5,
		"large": float64(1 << 60), "lowest": float64(math.MinInt64), "too-large": float64(math.MaxInt64), "huge": 1e300,
		"string": "1", "boolean": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	object, err := structpb.NewStruct(map[string]any{"n": 1})
	if err != nil {
		t.Fatal(err)
	}

	want := of.FlagMetadata{
		"set-integer": int64(3), "set-fraction": 3.5, "set-negative": int64(-4),
		"integer": int64(1), "whole-float": int64(10), "fraction": 1.5, "negative": int64(-7), "negative-fraction": -0.5,
		"large": int64(1) << 60, "lowest": int64(math.MinInt64), "too-large": float64(math.MaxInt64), "huge": 1e300,
		"string": "1", "boolean": true,
	}

	service := Service{
		logger: logr.Discard(),
		cache:  cache.NewCacheService(cache.DisabledValue, 0, logr.Discard()),
		client: &MockClient{
			booleanResponse: schemaV2.ResolveBooleanResponse{Value: ptrBool(true), Metadata: metadata},
			stringResponse:  schemaV2.ResolveStringResponse{Value: ptrString("x"), Metadata: metadata},
			floatResponse:   schemaV2.ResolveFloatResponse{Value: ptrFloat(2), Metadata: metadata},
			intResponse:     schemaV2.ResolveIntResponse{Value: ptrInt(2), Metadata: metadata},
			objResponse:     schemaV2.ResolveObjectResponse{Value: object, Metadata: metadata},
		},
	}

	ctx := t.Context()
	objectDetail := service.ResolveObject(ctx, "key", nil, map[string]any{})
	for name, got := range map[string]of.FlagMetadata{
		"bool":   service.ResolveBoolean(ctx, "key", false, map[string]any{}).FlagMetadata,
		"string": service.ResolveString(ctx, "key", "", map[string]any{}).FlagMetadata,
		"float":  service.ResolveFloat(ctx, "key", 0, map[string]any{}).FlagMetadata,
		"int":    service.ResolveInt(ctx, "key", 0, map[string]any{}).FlagMetadata,
		"object": objectDetail.FlagMetadata,
	} {
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("%s (-want +got):\n%s", name, diff)
		}
	}
	// A flag value is not metadata: its whole number stays a float64.
	if diff := cmp.Diff(map[string]any{"n": float64(1)}, objectDetail.Value); diff != "" {
		t.Errorf("object flag value (-want +got):\n%s", diff)
	}
}

// The conversion happens once, on the map built from the response, before the
// result is cached: a cached result is only ever read. Run with -race.
func TestCachedMetadataIsNotWrittenAgain(t *testing.T) {
	metadata, err := structpb.NewStruct(map[string]any{"integer": 1})
	if err != nil {
		t.Fatal(err)
	}
	service := Service{
		logger: logr.Discard(),
		cache:  cache.NewCacheService(cache.LRUValue, 10, logr.Discard()),
		client: &MockClient{booleanResponse: schemaV2.ResolveBooleanResponse{
			Value: ptrBool(true), Reason: string(of.StaticReason), Metadata: metadata,
		}},
	}
	service.ResolveBoolean(t.Context(), "key", false, map[string]any{})

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 50 {
				for _, key := range []string{"key", strconv.Itoa(i)} {
					detail := service.ResolveBoolean(t.Context(), key, false, map[string]any{})
					if diff := cmp.Diff(int64(1), detail.FlagMetadata["integer"]); diff != "" {
						t.Errorf("metadata (-want +got):\n%s", diff)
					}
				}
			}
		})
	}
	wg.Wait()
	if reason := service.ResolveBoolean(t.Context(), "key", false, map[string]any{}).Reason; reason != ReasonCached {
		t.Errorf("reason = %s, so the results above were not read from the cache", reason)
	}
}
