package flagd

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	process "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg/service/in_process"
	rpcService "github.com/open-feature/go-sdk-contrib/providers/flagd/pkg/service/rpc"
	of "github.com/open-feature/go-sdk/openfeature"
)

// stubEvaluator resolves every boolean flag to true with variant "custom". It uses only builtin types and
// satisfies flagdapi.Evaluator without referring to it.
type stubEvaluator struct{}

func (stubEvaluator) SetFlags(string) error                              { return nil }
func (stubEvaluator) SetFlagsAndGetChangedKeys(string) ([]string, error) { return nil, nil }
func (stubEvaluator) FlagSetMetadata() map[string]any                    { return nil }
func (stubEvaluator) ResolveBooleanValue(context.Context, string, map[string]any) (bool, string, string, map[string]any, error) {
	return true, "custom", "STATIC", nil, nil
}
func (stubEvaluator) ResolveStringValue(context.Context, string, map[string]any) (string, string, string, map[string]any, error) {
	return "", "", "ERROR", nil, errors.New("GENERAL")
}
func (stubEvaluator) ResolveIntValue(context.Context, string, map[string]any) (int64, string, string, map[string]any, error) {
	return 0, "", "ERROR", nil, errors.New("GENERAL")
}
func (stubEvaluator) ResolveFloatValue(context.Context, string, map[string]any) (float64, string, string, map[string]any, error) {
	return 0, "", "ERROR", nil, errors.New("GENERAL")
}
func (stubEvaluator) ResolveObjectValue(context.Context, string, map[string]any) (map[string]any, string, string, map[string]any, error) {
	return nil, "", "ERROR", nil, errors.New("GENERAL")
}

func TestWithEvaluator(t *testing.T) {
	offlinePath := filepath.Join(t.TempDir(), "flags.json")
	if err := os.WriteFile(offlinePath, []byte(`{"flags":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		options []ProviderOption
	}{
		{
			name:    "in-process",
			options: []ProviderOption{WithInProcessResolver(), WithCustomSyncProvider(process.NewDoNothingCustomSyncProvider())},
		},
		{
			name:    "file",
			options: []ProviderOption{WithFileResolver(), WithOfflineFilePath(offlinePath)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ev := stubEvaluator{}
			provider, err := NewProvider(append(tt.options, WithEvaluator(ev))...)
			if err != nil {
				t.Fatal(err)
			}
			if provider.providerConfiguration.Evaluator != ev {
				t.Fatalf("expected evaluator to be configured, got %v", provider.providerConfiguration.Evaluator)
			}
			if _, ok := provider.service.(*process.InProcess); !ok {
				t.Fatalf("expected in-process service, got %T", provider.service)
			}

			// the flag does not exist in the (empty) flag source, so only the custom evaluator can resolve it
			res := provider.BooleanEvaluation(context.Background(), "unknown-flag", false, nil)
			if !res.Value || res.Variant != "custom" || res.Reason != of.StaticReason {
				t.Fatalf("expected resolution from the custom evaluator, got %+v", res)
			}
		})
	}
}

func TestWithoutEvaluatorUsesDefault(t *testing.T) {
	provider, err := NewProvider(WithInProcessResolver(), WithCustomSyncProvider(process.NewDoNothingCustomSyncProvider()))
	if err != nil {
		t.Fatal(err)
	}
	if provider.providerConfiguration.Evaluator != nil {
		t.Fatalf("expected no evaluator by default, got %v", provider.providerConfiguration.Evaluator)
	}
	res := provider.BooleanEvaluation(context.Background(), "unknown-flag", false, nil)
	if res.Error() == nil || res.ResolutionDetail().ErrorCode != of.FlagNotFoundCode {
		t.Fatalf("expected FLAG_NOT_FOUND from the default evaluator, got %+v", res)
	}
}

func TestWithEvaluatorIgnoredInRPCMode(t *testing.T) {
	// like the Java provider, the evaluator only applies to in-process (and file) mode and is ignored for RPC
	provider, err := NewProvider(WithRPCResolver(), WithEvaluator(stubEvaluator{}))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := provider.service.(*rpcService.Service); !ok {
		t.Fatalf("expected RPC service, got %T", provider.service)
	}
}
