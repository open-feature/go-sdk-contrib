package process

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sync"

	"go.uber.org/zap"

	"github.com/open-feature/flagd/core/pkg/evaluator"
	"github.com/open-feature/flagd/core/pkg/logger"
	"github.com/open-feature/flagd/core/pkg/model"
	"github.com/open-feature/flagd/core/pkg/store"
	isync "github.com/open-feature/flagd/core/pkg/sync"
	flagdapi "github.com/open-feature/go-sdk-contrib/tools/flagd-api"
)

// errChangeDetectionUnavailable means the flag store could not be read before an update; the sync is dropped
// without an event (the error is logged).
var errChangeDetectionUnavailable = errors.New("change detection unavailable")

// dataSyncEvaluator is implemented by the default evaluator, which needs the whole sync payload rather than
// only its flag configuration JSON: flagd/core's store records the payload's source and honours its
// IncrementalUpdates flag. Custom evaluators receive only the JSON, as in the Java provider.
type dataSyncEvaluator interface {
	setDataSyncAndGetChangedKeys(payload isync.DataSync) ([]string, error)
}

// flagdCoreEvaluator is the default flagdapi.Evaluator: flagd/core's JSON evaluator and flag store, the
// counterpart of the Java provider's FlagdCore.
type flagdCoreEvaluator struct {
	evaluator *evaluator.JSON
	store     *store.Store
	logger    *logger.Logger
	source    string

	mtx             sync.RWMutex
	flagSetMetadata map[string]any
}

var (
	_ flagdapi.Evaluator = (*flagdCoreEvaluator)(nil)
	_ dataSyncEvaluator  = (*flagdCoreEvaluator)(nil)
)

// newFlagdCoreEvaluator creates the default evaluator; source is the flag source URI of the sync provider.
func newFlagdCoreEvaluator(log *logger.Logger, source string) *flagdCoreEvaluator {
	flagStore := store.NewFlags()
	flagStore.FlagSources = append(flagStore.FlagSources, source)
	return &flagdCoreEvaluator{
		evaluator: evaluator.NewJSON(log, flagStore),
		store:     flagStore,
		logger:    log,
		source:    source,
	}
}

func (f *flagdCoreEvaluator) SetFlags(flagConfigurationJSON string) error {
	_, err := f.SetFlagsAndGetChangedKeys(flagConfigurationJSON)
	return err
}

func (f *flagdCoreEvaluator) SetFlagsAndGetChangedKeys(flagConfigurationJSON string) ([]string, error) {
	return f.setDataSyncAndGetChangedKeys(isync.DataSync{FlagData: flagConfigurationJSON, Source: f.source})
}

func (f *flagdCoreEvaluator) setDataSyncAndGetChangedKeys(payload isync.DataSync) ([]string, error) {
	// Get current state before update to detect changes
	oldFlags, _, err := f.store.GetAll(context.Background(), &store.Selector{})
	if err != nil {
		f.logger.Error("failed to get old flags for change detection", zap.Error(err))
		return nil, errChangeDetectionUnavailable
	}
	oldFlagMap := make(map[string]model.Flag, len(oldFlags))
	for _, flag := range oldFlags {
		oldFlagMap[flag.Key] = flag
	}

	if err := f.evaluator.SetState(payload); err != nil {
		return nil, err
	}
	f.setFlagSetMetadata(payload.FlagData)

	// Compute changed flags by comparing old and new state
	newFlags, _, err := f.store.GetAll(context.Background(), &store.Selector{})
	if err != nil {
		f.logger.Error("failed to get new flags for change detection", zap.Error(err))
		return nil, nil
	}
	return computeChangedFlags(oldFlagMap, newFlags), nil
}

// setFlagSetMetadata records the top-level metadata of a configuration flagd/core accepted.
func (f *flagdCoreEvaluator) setFlagSetMetadata(flagConfigurationJSON string) {
	var definition struct {
		Metadata map[string]any `json:"metadata"`
	}
	if err := json.Unmarshal([]byte(flagConfigurationJSON), &definition); err != nil {
		f.logger.Debug("failed to read flag set metadata", zap.Error(err))
	}
	f.mtx.Lock()
	defer f.mtx.Unlock()
	f.flagSetMetadata = definition.Metadata
}

func (f *flagdCoreEvaluator) FlagSetMetadata() map[string]any {
	f.mtx.RLock()
	defer f.mtx.RUnlock()
	metadata := make(map[string]any, len(f.flagSetMetadata))
	for k, v := range f.flagSetMetadata {
		metadata[k] = v
	}
	return metadata
}

func (f *flagdCoreEvaluator) ResolveBooleanValue(ctx context.Context, flagKey string, evaluationContext map[string]any) (
	bool, string, string, map[string]any, error) {
	return f.evaluator.ResolveBooleanValue(ctx, "", flagKey, evaluationContext)
}

func (f *flagdCoreEvaluator) ResolveStringValue(ctx context.Context, flagKey string, evaluationContext map[string]any) (
	string, string, string, map[string]any, error) {
	return f.evaluator.ResolveStringValue(ctx, "", flagKey, evaluationContext)
}

func (f *flagdCoreEvaluator) ResolveIntValue(ctx context.Context, flagKey string, evaluationContext map[string]any) (
	int64, string, string, map[string]any, error) {
	return f.evaluator.ResolveIntValue(ctx, "", flagKey, evaluationContext)
}

func (f *flagdCoreEvaluator) ResolveFloatValue(ctx context.Context, flagKey string, evaluationContext map[string]any) (
	float64, string, string, map[string]any, error) {
	return f.evaluator.ResolveFloatValue(ctx, "", flagKey, evaluationContext)
}

func (f *flagdCoreEvaluator) ResolveObjectValue(ctx context.Context, flagKey string, evaluationContext map[string]any) (
	map[string]any, string, string, map[string]any, error) {
	return f.evaluator.ResolveObjectValue(ctx, "", flagKey, evaluationContext)
}

// computeChangedFlags compares old and new flag states and returns keys that changed
func computeChangedFlags(oldFlagMap map[string]model.Flag, newFlags []model.Flag) []string {
	changedKeys := make([]string, 0)
	newKeys := make(map[string]struct{}, len(newFlags))

	// Check for added or modified flags
	for _, flag := range newFlags {
		newKeys[flag.Key] = struct{}{}
		oldFlag, exists := oldFlagMap[flag.Key]

		if !exists || !reflect.DeepEqual(oldFlag, flag) {
			changedKeys = append(changedKeys, flag.Key)
		}
	}

	// Check for deleted flags
	for key := range oldFlagMap {
		if _, exists := newKeys[key]; !exists {
			changedKeys = append(changedKeys, key)
		}
	}

	return changedKeys
}
